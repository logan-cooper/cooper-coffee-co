package products_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/google/uuid"

	"github.com/logancooper/roastery/backend/internal/products"
)

// mockPresigner implements products.S3Presigner for testing.
type mockPresigner struct {
	capturedExpiry time.Duration
	returnURL      string
	returnErr      error
}

func (m *mockPresigner) PresignPutObject(
	_ context.Context,
	_ *s3.PutObjectInput,
	opts ...func(*s3.PresignOptions),
) (*v4.PresignedHTTPRequest, error) {
	if m.returnErr != nil {
		return nil, m.returnErr
	}

	// Apply options to capture what was set
	options := s3.PresignOptions{}
	for _, opt := range opts {
		opt(&options)
	}
	m.capturedExpiry = options.Expires

	url := m.returnURL
	if url == "" {
		url = "https://bucket.s3.amazonaws.com/presigned-key?sig=xxx"
	}

	return &v4.PresignedHTTPRequest{
		URL:    url,
		Method: http.MethodPut,
	}, nil
}

// imageServiceForTest creates an ImageService backed by the mock presigner.
func imageServiceForTest(mock *mockPresigner) products.ImageService {
	// We need to reach the unexported s3ImageService constructor.
	// Since NewImageService accepts *s3.PresignClient (concrete type) we test
	// via the exported interface by using a test-only constructor.
	// This test file is in the products_test package, so we rely on
	// NewImageServiceWithPresigner being package-private but testable via
	// the exported test hook below.
	return products.NewImageServiceWithPresigner(mock, "test-bucket", "https://cdn.example.com")
}

func TestPresignUpload_Expiry(t *testing.T) {
	mock := &mockPresigner{}
	svc := imageServiceForTest(mock)

	_, _, err := svc.PresignUpload(context.Background(), uuid.New(), "image/jpeg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if mock.capturedExpiry != 5*time.Minute {
		t.Errorf("expected 5m expiry, got %v", mock.capturedExpiry)
	}
}

func TestPresignUpload_InvalidContentType(t *testing.T) {
	mock := &mockPresigner{}
	svc := imageServiceForTest(mock)

	_, _, err := svc.PresignUpload(context.Background(), uuid.New(), "image/gif")
	if err == nil {
		t.Fatal("expected error for unsupported content type")
	}
	if !errors.Is(err, products.ErrContentType) {
		t.Errorf("expected ErrContentType, got %v", err)
	}
}

func TestPresignUpload_ReturnsCloudfrontURL(t *testing.T) {
	mock := &mockPresigner{}
	svc := imageServiceForTest(mock)

	_, imageURL, err := svc.PresignUpload(context.Background(), uuid.New(), "image/png")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(imageURL) == 0 {
		t.Error("expected non-empty image URL")
	}

	// Must start with our CloudFront base, not an S3 URL
	if imageURL[:len("https://cdn.example.com")] != "https://cdn.example.com" {
		t.Errorf("image URL should start with CloudFront base, got %s", imageURL)
	}
}

func TestPresignUpload_S3Error(t *testing.T) {
	mock := &mockPresigner{returnErr: errors.New("aws error")}
	svc := imageServiceForTest(mock)

	_, _, err := svc.PresignUpload(context.Background(), uuid.New(), "image/jpeg")
	if err == nil {
		t.Fatal("expected error when S3 presign fails")
	}
}
