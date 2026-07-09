package orders

import (
	"time"

	"github.com/google/uuid"
)

type OrderItem struct {
	ProductID      uuid.UUID `json:"product_id"`
	Quantity       int       `json:"quantity"`
	UnitPriceCents int       `json:"unit_price_cents"`
	LineTotalCents int       `json:"line_total_cents"`
}

type Order struct {
	ID             uuid.UUID   `json:"id"`
	UserSub        string      `json:"-"`
	Items          []OrderItem `json:"items"`
	TotalCents     int         `json:"total_cents"`
	Status         string      `json:"status"`
	IdempotencyKey string      `json:"-"`
	RequestHash    string      `json:"-"`
	CreatedAt      time.Time   `json:"created_at"`
}

type OrderItemRequest struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int       `json:"quantity"`
}

type CreateOrderRequest struct {
	Items []OrderItemRequest `json:"items"`
}
