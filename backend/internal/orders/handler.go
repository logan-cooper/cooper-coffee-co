package orders

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/logancooper/roastery/backend/internal/auth"
	apimiddleware "github.com/logancooper/roastery/backend/internal/middleware"
)

// RegisterRoutes mounts order routes onto the given router.
func RegisterRoutes(r chi.Router, svc Service, authProvider *auth.Provider) {
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth(authProvider))
		r.Post("/", createHandler(svc))
	})
}

func createHandler(svc Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userSub := apimiddleware.GetUserID(r.Context())
		if userSub == "" {
			apimiddleware.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
			return
		}

		idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))

		var req CreateOrderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "invalid request body")
			return
		}

		order, replayed, err := svc.Create(r.Context(), userSub, idempotencyKey, req)
		if err != nil {
			writeServiceError(w, err)
			return
		}

		status := http.StatusCreated
		if replayed {
			// The order already existed; return it unchanged so retries are safe.
			w.Header().Set("Idempotency-Replayed", "true")
			status = http.StatusOK
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(order)
	}
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrKeyRequired):
		apimiddleware.WriteError(w, http.StatusBadRequest, "IDEMPOTENCY_KEY_REQUIRED", err.Error())
	case errors.Is(err, ErrKeyTooLong):
		apimiddleware.WriteError(w, http.StatusBadRequest, "IDEMPOTENCY_KEY_INVALID", err.Error())
	case errors.Is(err, ErrMissingProduct):
		apimiddleware.WriteError(w, http.StatusBadRequest, "MISSING_FIELD", err.Error())
	case errors.Is(err, ErrNoItems), errors.Is(err, ErrTooManyItems), errors.Is(err, ErrDuplicateItem):
		apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_ITEMS", err.Error())
	case errors.Is(err, ErrInvalidQuantity):
		apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_QUANTITY", err.Error())
	case errors.Is(err, ErrKeyReused):
		apimiddleware.WriteError(w, http.StatusConflict, "IDEMPOTENCY_KEY_REUSED", err.Error())
	case errors.Is(err, ErrProductNotFound):
		apimiddleware.WriteError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "product not found")
	case errors.Is(err, ErrInsufficientStock):
		// err carries the product ID so the client can point at the line.
		apimiddleware.WriteError(w, http.StatusConflict, "INSUFFICIENT_STOCK", err.Error())
	default:
		apimiddleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
