package products

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrInvalidRoastLevel = errors.New("roast_level must be 'light', 'medium', or 'dark'")
	ErrInvalidPrice      = errors.New("price_cents must be greater than zero")
	ErrInvalidSlug       = errors.New("slug must contain only lowercase letters, numbers, and hyphens")
	ErrMissingField      = errors.New("required field missing")
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Service defines business logic operations on products.
type Service interface {
	List(ctx context.Context, params ListParams) (*ListResponse, error)
	Get(ctx context.Context, idOrSlug string) (*Product, error)
	Create(ctx context.Context, req CreateProductRequest) (*Product, error)
	Update(ctx context.Context, id uuid.UUID, req UpdateProductRequest) (*Product, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type productService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &productService{repo: repo}
}

func (s *productService) List(ctx context.Context, params ListParams) (*ListResponse, error) {
	items, nextCursor, err := s.repo.List(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	if items == nil {
		items = []Product{}
	}
	return &ListResponse{Data: items, NextCursor: nextCursor}, nil
}

func (s *productService) Get(ctx context.Context, idOrSlug string) (*Product, error) {
	return s.repo.GetByIDOrSlug(ctx, idOrSlug)
}

func (s *productService) Create(ctx context.Context, req CreateProductRequest) (*Product, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, fmt.Errorf("%w: name", ErrMissingField)
	}
	if strings.TrimSpace(req.Slug) == "" {
		return nil, fmt.Errorf("%w: slug", ErrMissingField)
	}
	if strings.TrimSpace(req.Origin) == "" {
		return nil, fmt.Errorf("%w: origin", ErrMissingField)
	}
	if !req.RoastLevel.Valid() {
		return nil, ErrInvalidRoastLevel
	}
	if req.PriceCents <= 0 {
		return nil, ErrInvalidPrice
	}
	if !slugPattern.MatchString(req.Slug) {
		return nil, ErrInvalidSlug
	}

	return s.repo.Create(ctx, req)
}

func (s *productService) Update(ctx context.Context, id uuid.UUID, req UpdateProductRequest) (*Product, error) {
	if req.RoastLevel != nil && !req.RoastLevel.Valid() {
		return nil, ErrInvalidRoastLevel
	}
	if req.PriceCents != nil && *req.PriceCents <= 0 {
		return nil, ErrInvalidPrice
	}
	if req.Slug != nil && !slugPattern.MatchString(*req.Slug) {
		return nil, ErrInvalidSlug
	}
	return s.repo.Update(ctx, id, req)
}

func (s *productService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id)
}
