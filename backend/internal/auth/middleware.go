package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	jwtmiddleware "github.com/auth0/go-jwt-middleware/v2"
	"github.com/auth0/go-jwt-middleware/v2/jwks"
	"github.com/auth0/go-jwt-middleware/v2/validator"

	apimiddleware "github.com/logancooper/roastery/backend/internal/middleware"
)

type contextKey string

const claimsKey contextKey = "jwt_claims"

// CustomClaims holds Cognito-specific JWT fields beyond the standard registered claims.
type CustomClaims struct {
	Groups   []string `json:"cognito:groups"`
	TokenUse string   `json:"token_use"`
}

func (c CustomClaims) Validate(_ context.Context) error {
	return nil
}

// Provider wraps a configured JWT middleware for reuse across routes.
type Provider struct {
	jwtMiddleware *jwtmiddleware.JWTMiddleware
}

// NewProvider creates a JWKS-backed JWT validator for the given Cognito issuer URL.
// Returns a no-op provider when issuerURL is empty (local dev without Cognito).
func NewProvider(issuerURL string) *Provider {
	if issuerURL == "" {
		return &Provider{}
	}

	issuerURI, err := url.Parse(issuerURL)
	if err != nil {
		panic("auth: invalid issuer URL: " + err.Error())
	}

	keyProvider := jwks.NewCachingProvider(issuerURI, 0)

	jwtValidator, err := validator.New(
		keyProvider.KeyFunc,
		validator.RS256,
		issuerURL,
		[]string{""},
		validator.WithCustomClaims(func() validator.CustomClaims {
			return &CustomClaims{}
		}),
	)
	if err != nil {
		panic("auth: failed to create validator: " + err.Error())
	}

	mw := jwtmiddleware.New(
		jwtValidator.ValidateToken,
		jwtmiddleware.WithErrorHandler(authErrorHandler),
	)

	return &Provider{jwtMiddleware: mw}
}

func authErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	apimiddleware.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or missing token")
}

// RequireAuth validates the Bearer token and injects validated claims into context.
// Returns 401 with a structured error body on any failure — never 500.
func RequireAuth(p *Provider) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if p.jwtMiddleware == nil {
			// Local dev only (COGNITO_ISSUER unset): decode the Bearer payload without
			// signature verification and inject claims so RequireAdmin works. This branch
			// is unreachable in prod because COGNITO_ISSUER is always set there.
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				claims := decodeStubBearer(r)
				if claims != nil {
					ctx := context.WithValue(r.Context(), claimsKey, claims)
					ctx = apimiddleware.WithUserID(ctx, claims.RegisteredClaims.Subject)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
				next.ServeHTTP(w, r)
			})
		}

		return p.jwtMiddleware.CheckJWT(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(jwtmiddleware.ContextKey{}).(*validator.ValidatedClaims)
			if !ok || claims == nil {
				apimiddleware.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid token claims")
				return
			}

			// Store claims under our own key for downstream handlers
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			// Inject user ID for structured logging
			ctx = apimiddleware.WithUserID(ctx, claims.RegisteredClaims.Subject)

			next.ServeHTTP(w, r.WithContext(ctx))
		}))
	}
}

// decodeStubBearer extracts groups + subject from a Bearer token's payload without
// verifying its signature. Local-dev only — see RequireAuth's no-op branch.
func decodeStubBearer(r *http.Request) *validator.ValidatedClaims {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return nil
	}
	token := strings.TrimPrefix(header, "Bearer ")
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		// Try standard base64 as a fallback (some clients pad)
		payloadBytes, err = base64.StdEncoding.DecodeString(parts[1])
		if err != nil {
			return nil
		}
	}
	var payload struct {
		Sub    string   `json:"sub"`
		Groups []string `json:"cognito:groups"`
	}
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		return nil
	}
	return &validator.ValidatedClaims{
		RegisteredClaims: validator.RegisteredClaims{Subject: payload.Sub},
		CustomClaims:     &CustomClaims{Groups: payload.Groups},
	}
}

// RequireAdmin checks that the validated JWT contains "admins" in cognito:groups.
// Must be chained after RequireAuth.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(claimsKey).(*validator.ValidatedClaims)
		if !ok || claims == nil {
			apimiddleware.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
			return
		}

		custom, ok := claims.CustomClaims.(*CustomClaims)
		if !ok || custom == nil {
			apimiddleware.WriteError(w, http.StatusForbidden, "FORBIDDEN", "admin access required")
			return
		}

		for _, g := range custom.Groups {
			if g == "admins" {
				next.ServeHTTP(w, r)
				return
			}
		}

		apimiddleware.WriteError(w, http.StatusForbidden, "FORBIDDEN", "admin access required")
	})
}

// GetClaims retrieves validated JWT claims from the request context.
func GetClaims(ctx context.Context) (*validator.ValidatedClaims, bool) {
	claims, ok := ctx.Value(claimsKey).(*validator.ValidatedClaims)
	return claims, ok
}
