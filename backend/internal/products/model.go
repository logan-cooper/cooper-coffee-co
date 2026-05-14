package products

import (
	"time"

	"github.com/google/uuid"
)

type RoastLevel string

const (
	RoastLight  RoastLevel = "light"
	RoastMedium RoastLevel = "medium"
	RoastDark   RoastLevel = "dark"
)

func (r RoastLevel) Valid() bool {
	switch r {
	case RoastLight, RoastMedium, RoastDark:
		return true
	}
	return false
}

type Product struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	Slug          string     `json:"slug"`
	Origin        string     `json:"origin"`
	RoastLevel    RoastLevel `json:"roast_level"`
	Description   string     `json:"description,omitempty"`
	PriceCents    int        `json:"price_cents"`
	StockQuantity int        `json:"stock_quantity"`
	ImageURL      string     `json:"image_url,omitempty"`
	IsFeatured    bool       `json:"is_featured"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type CreateProductRequest struct {
	Name          string     `json:"name"`
	Slug          string     `json:"slug"`
	Origin        string     `json:"origin"`
	RoastLevel    RoastLevel `json:"roast_level"`
	Description   string     `json:"description"`
	PriceCents    int        `json:"price_cents"`
	StockQuantity int        `json:"stock_quantity"`
	IsFeatured    bool       `json:"is_featured"`
}

type UpdateProductRequest struct {
	Name          *string     `json:"name"`
	Slug          *string     `json:"slug"`
	Origin        *string     `json:"origin"`
	RoastLevel    *RoastLevel `json:"roast_level"`
	Description   *string     `json:"description"`
	PriceCents    *int        `json:"price_cents"`
	StockQuantity *int        `json:"stock_quantity"`
	ImageURL      *string     `json:"image_url"`
	IsFeatured    *bool       `json:"is_featured"`
}

type ListParams struct {
	Cursor     string
	Limit      int
	RoastLevel string
}

type ListResponse struct {
	Data       []Product `json:"data"`
	NextCursor string    `json:"next_cursor,omitempty"`
}
