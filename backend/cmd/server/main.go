package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/logancooper/roastery/backend/internal/auth"
	"github.com/logancooper/roastery/backend/internal/db"
	"github.com/logancooper/roastery/backend/internal/health"
	apimiddleware "github.com/logancooper/roastery/backend/internal/middleware"
	"github.com/logancooper/roastery/backend/internal/orders"
	"github.com/logancooper/roastery/backend/internal/products"
)

type appConfig struct {
	Port              string
	DatabaseURL       string
	AWSRegion         string
	S3Bucket          string
	CloudFrontBaseURL string
	CognitoIssuer     string
	DBSecretName      string
}

func loadConfig() appConfig {
	return appConfig{
		Port:              envOrDefault("PORT", "8080"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		AWSRegion:         envOrDefault("AWS_REGION", "us-east-1"),
		S3Bucket:          os.Getenv("S3_BUCKET"),
		CloudFrontBaseURL: os.Getenv("CLOUDFRONT_BASE_URL"),
		CognitoIssuer:     os.Getenv("COGNITO_ISSUER"),
		DBSecretName:      os.Getenv("DB_SECRET_NAME"),
	}
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg := loadConfig()

	ctx := context.Background()

	// If DB_SECRET_NAME is set, fetch connection string from Secrets Manager
	if cfg.DBSecretName != "" && cfg.DatabaseURL == "" {
		url, err := fetchDBURLFromSecrets(ctx, cfg.DBSecretName, cfg.AWSRegion)
		if err != nil {
			logger.Error("failed to load DB secret", "error", err)
			os.Exit(1)
		}
		cfg.DatabaseURL = url
	}

	if cfg.DatabaseURL == "" {
		logger.Error("DATABASE_URL or DB_SECRET_NAME must be set")
		os.Exit(1)
	}

	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// AWS SDK config
	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(cfg.AWSRegion))
	if err != nil {
		logger.Error("failed to load AWS config", "error", err)
		os.Exit(1)
	}

	// Locally, presigned URLs must point at the browser-reachable LocalStack host
	// (localhost:4566) and use path-style so the bucket isn't put into the hostname.
	// In prod, AWS_S3_PRESIGN_ENDPOINT is unset and the SDK defaults handle real S3.
	s3Client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if ep := os.Getenv("AWS_S3_PRESIGN_ENDPOINT"); ep != "" {
			o.BaseEndpoint = aws.String(ep)
			o.UsePathStyle = true
		}
	})
	presignClient := s3.NewPresignClient(s3Client)

	// Auth provider
	authProvider := auth.NewProvider(cfg.CognitoIssuer)

	// Product dependencies
	productRepo := products.NewRepository(pool)
	imageService := products.NewImageService(presignClient, cfg.S3Bucket, cfg.CloudFrontBaseURL)
	productService := products.NewService(productRepo)

	// Order dependencies
	orderRepo := orders.NewRepository(pool)
	orderService := orders.NewService(orderRepo)

	// Router
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Request-ID", "Idempotency-Key"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	r.Use(chimiddleware.Recoverer)
	r.Use(apimiddleware.RequestID)
	r.Use(apimiddleware.Logger(logger))

	r.Get("/health", health.Handler(pool))

	r.Route("/products", func(r chi.Router) {
		products.RegisterRoutes(r, productService, imageService, authProvider)
	})

	r.Route("/orders", func(r chi.Router) {
		orders.RegisterRoutes(r, orderService, authProvider)
	})

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	done := make(chan struct{})
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
		<-quit

		logger.Info("shutting down server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown error", "error", err)
		}
		close(done)
	}()

	logger.Info("server starting", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}

	<-done
	logger.Info("server stopped")
}

type dbSecret struct {
	URL string `json:"url"`
}

func fetchDBURLFromSecrets(ctx context.Context, secretName, region string) (string, error) {
	awsCfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return "", fmt.Errorf("load aws config: %w", err)
	}

	client := secretsmanager.NewFromConfig(awsCfg)
	out, err := client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: &secretName,
	})
	if err != nil {
		return "", fmt.Errorf("get secret: %w", err)
	}

	var secret dbSecret
	if err := json.Unmarshal([]byte(*out.SecretString), &secret); err != nil {
		return "", fmt.Errorf("parse secret: %w", err)
	}

	return secret.URL, nil
}
