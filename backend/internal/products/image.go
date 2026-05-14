package products

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/google/uuid"
)

var ErrContentType = errors.New("content_type must be image/jpeg or image/png")

// ImageService generates pre-signed S3 upload URLs and returns the resulting CloudFront URL.
type ImageService interface {
	PresignUpload(ctx context.Context, productID uuid.UUID, contentType string) (uploadURL, imageURL string, err error)
}

// S3Presigner abstracts s3.PresignClient so the image service is testable.
type S3Presigner interface {
	PresignPutObject(ctx context.Context, input *s3.PutObjectInput, opts ...func(*s3.PresignOptions)) (*v4.PresignedHTTPRequest, error)
}

type s3ImageService struct {
	presigner S3Presigner
	bucket    string
	cfBase    string // CloudFront base URL, e.g. https://d1234.cloudfront.net
}

func NewImageService(client *s3.PresignClient, bucket, cfBase string) ImageService {
	return &s3ImageService{
		presigner: client,
		bucket:    bucket,
		cfBase:    cfBase,
	}
}

// NewImageServiceWithPresigner allows tests to inject a mock presigner.
func NewImageServiceWithPresigner(presigner S3Presigner, bucket, cfBase string) ImageService {
	return &s3ImageService{presigner: presigner, bucket: bucket, cfBase: cfBase}
}

func (svc *s3ImageService) PresignUpload(ctx context.Context, productID uuid.UUID, contentType string) (string, string, error) {
	if contentType != "image/jpeg" && contentType != "image/png" {
		return "", "", ErrContentType
	}

	ext := "jpg"
	if contentType == "image/png" {
		ext = "png"
	}

	key := fmt.Sprintf("products/%s/%s.%s", productID, uuid.New(), ext)

	req, err := svc.presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(svc.bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = 5 * time.Minute
	})
	if err != nil {
		return "", "", fmt.Errorf("presign upload: %w", err)
	}

	imageURL := fmt.Sprintf("%s/%s", svc.cfBase, key)

	return req.URL, imageURL, nil
}
