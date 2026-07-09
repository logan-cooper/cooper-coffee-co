package orders_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/logancooper/roastery/backend/internal/orders"
)

// fakeRepo records calls and returns a canned order, simulating replays.
type fakeRepo struct {
	stored *orders.Order
	calls  int
}

func (f *fakeRepo) CreateIdempotent(_ context.Context, userSub, key, hash string, req orders.CreateOrderRequest) (*orders.Order, bool, error) {
	f.calls++
	if f.stored != nil {
		return f.stored, true, nil
	}
	items := make([]orders.OrderItem, len(req.Items))
	total := 0
	for i, it := range req.Items {
		items[i] = orders.OrderItem{
			ProductID:      it.ProductID,
			Quantity:       it.Quantity,
			UnitPriceCents: 1500,
			LineTotalCents: 1500 * it.Quantity,
		}
		total += 1500 * it.Quantity
	}
	f.stored = &orders.Order{
		ID:             uuid.New(),
		UserSub:        userSub,
		Items:          items,
		TotalCents:     total,
		Status:         "confirmed",
		IdempotencyKey: key,
		RequestHash:    hash,
	}
	return f.stored, false, nil
}

func oneItem(productID uuid.UUID, qty int) orders.CreateOrderRequest {
	return orders.CreateOrderRequest{
		Items: []orders.OrderItemRequest{{ProductID: productID, Quantity: qty}},
	}
}

func TestCreate_Validation(t *testing.T) {
	productID := uuid.New()

	manyItems := orders.CreateOrderRequest{}
	for i := 0; i < 21; i++ {
		manyItems.Items = append(manyItems.Items, orders.OrderItemRequest{ProductID: uuid.New(), Quantity: 1})
	}

	tests := []struct {
		name    string
		key     string
		req     orders.CreateOrderRequest
		wantErr error
	}{
		{"missing key", "", oneItem(productID, 1), orders.ErrKeyRequired},
		{"key too long", string(make([]byte, 256)), oneItem(productID, 1), orders.ErrKeyTooLong},
		{"no items", "key-1", orders.CreateOrderRequest{}, orders.ErrNoItems},
		{"too many items", "key-1", manyItems, orders.ErrTooManyItems},
		{"missing product", "key-1", oneItem(uuid.Nil, 1), orders.ErrMissingProduct},
		{"zero quantity", "key-1", oneItem(productID, 0), orders.ErrInvalidQuantity},
		{"negative quantity", "key-1", oneItem(productID, -3), orders.ErrInvalidQuantity},
		{"excessive quantity", "key-1", oneItem(productID, 101), orders.ErrInvalidQuantity},
		{"duplicate product", "key-1", orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
			{ProductID: productID, Quantity: 1},
			{ProductID: productID, Quantity: 2},
		}}, orders.ErrDuplicateItem},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{}
			svc := orders.NewService(repo)
			_, _, err := svc.Create(context.Background(), "user-1", tt.key, tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
			if repo.calls != 0 {
				t.Fatalf("repo should not be called on validation failure, got %d calls", repo.calls)
			}
		})
	}
}

func TestCreate_ReplayReturnsSameOrder(t *testing.T) {
	repo := &fakeRepo{}
	svc := orders.NewService(repo)
	req := oneItem(uuid.New(), 2)

	first, replayed, err := svc.Create(context.Background(), "user-1", "key-1", req)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	if replayed {
		t.Fatal("first create should not be a replay")
	}

	second, replayed, err := svc.Create(context.Background(), "user-1", "key-1", req)
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	if !replayed {
		t.Fatal("second create with same key should be a replay")
	}
	if second.ID != first.ID {
		t.Fatalf("replay returned different order: %s vs %s", second.ID, first.ID)
	}
}

func TestCreate_HashIgnoresItemOrder(t *testing.T) {
	repo := &fakeRepo{}
	svc := orders.NewService(repo)
	a, b := uuid.New(), uuid.New()

	req1 := orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
		{ProductID: a, Quantity: 1}, {ProductID: b, Quantity: 2},
	}}
	req2 := orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
		{ProductID: b, Quantity: 2}, {ProductID: a, Quantity: 1},
	}}

	if _, _, err := svc.Create(context.Background(), "user-1", "key-1", req1); err != nil {
		t.Fatalf("first create: %v", err)
	}
	// Same cart, different item order: must replay, not reject as key reuse.
	_, replayed, err := svc.Create(context.Background(), "user-1", "key-1", req2)
	if err != nil {
		t.Fatalf("reordered replay: %v", err)
	}
	if !replayed {
		t.Fatal("reordered cart with same key should be a replay")
	}
}

func TestCreate_KeyReuseWithDifferentPayloadRejected(t *testing.T) {
	repo := &fakeRepo{}
	svc := orders.NewService(repo)

	_, _, err := svc.Create(context.Background(), "user-1", "key-1", oneItem(uuid.New(), 1))
	if err != nil {
		t.Fatalf("first create: %v", err)
	}

	// Same key, different cart: must be rejected, not silently replayed.
	_, _, err = svc.Create(context.Background(), "user-1", "key-1", oneItem(uuid.New(), 1))
	if !errors.Is(err, orders.ErrKeyReused) {
		t.Fatalf("expected ErrKeyReused, got %v", err)
	}
}
