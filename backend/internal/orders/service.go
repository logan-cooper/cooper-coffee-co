package orders

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
)

const (
	maxItemsPerOrder     = 20
	maxQuantityPerItem   = 100
	maxIdempotencyKeyLen = 255
)

var (
	ErrNoItems         = errors.New("order must contain at least one item")
	ErrTooManyItems    = errors.New("order cannot contain more than 20 items")
	ErrDuplicateItem   = errors.New("order contains the same product more than once")
	ErrInvalidQuantity = errors.New("item quantity must be between 1 and 100")
	ErrMissingProduct  = errors.New("product_id is required for every item")
	ErrKeyRequired     = errors.New("Idempotency-Key header is required")
	ErrKeyTooLong      = errors.New("Idempotency-Key must be at most 255 characters")
	ErrKeyReused       = errors.New("Idempotency-Key was already used with a different request")
)

// Service defines business logic for placing orders.
type Service interface {
	// Create places an order idempotently. replayed is true when the
	// idempotency key matched a previously placed order.
	Create(ctx context.Context, userSub, idempotencyKey string, req CreateOrderRequest) (order *Order, replayed bool, err error)
}

type orderService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &orderService{repo: repo}
}

func (s *orderService) Create(ctx context.Context, userSub, idempotencyKey string, req CreateOrderRequest) (*Order, bool, error) {
	if idempotencyKey == "" {
		return nil, false, ErrKeyRequired
	}
	if len(idempotencyKey) > maxIdempotencyKeyLen {
		return nil, false, ErrKeyTooLong
	}
	if len(req.Items) == 0 {
		return nil, false, ErrNoItems
	}
	if len(req.Items) > maxItemsPerOrder {
		return nil, false, ErrTooManyItems
	}
	seen := make(map[uuid.UUID]bool, len(req.Items))
	for _, item := range req.Items {
		if item.ProductID == uuid.Nil {
			return nil, false, ErrMissingProduct
		}
		if item.Quantity < 1 || item.Quantity > maxQuantityPerItem {
			return nil, false, ErrInvalidQuantity
		}
		if seen[item.ProductID] {
			return nil, false, fmt.Errorf("%w: %s", ErrDuplicateItem, item.ProductID)
		}
		seen[item.ProductID] = true
	}

	hash := requestHash(req)

	order, replayed, err := s.repo.CreateIdempotent(ctx, userSub, idempotencyKey, hash, req)
	if err != nil {
		return nil, false, err
	}

	// A replayed key must carry the same request; otherwise the client is
	// reusing a key for a different purchase, which is a bug on their side.
	if replayed && order.RequestHash != hash {
		return nil, false, ErrKeyReused
	}

	return order, replayed, nil
}

// requestHash fingerprints the order payload so key reuse with a different
// cart can be rejected instead of silently returning an unrelated order.
// Items are sorted so the fingerprint is independent of cart ordering.
func requestHash(req CreateOrderRequest) string {
	parts := make([]string, len(req.Items))
	for i, item := range req.Items {
		parts[i] = fmt.Sprintf("%s:%d", item.ProductID, item.Quantity)
	}
	sort.Strings(parts)
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:])
}
