package products

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/logancooper/roastery/backend/internal/auth"
	apimiddleware "github.com/logancooper/roastery/backend/internal/middleware"
)

// RegisterRoutes mounts all product routes onto the given router.
func RegisterRoutes(r chi.Router, svc Service, imgSvc ImageService, authProvider *auth.Provider) {
	requireAuth := auth.RequireAuth(authProvider)

	// Public endpoints
	r.Get("/", listHandler(svc))
	r.Get("/{id}", getHandler(svc))

	// Admin endpoints
	r.Group(func(r chi.Router) {
		r.Use(requireAuth)
		r.Use(auth.RequireAdmin)
		r.Post("/", createHandler(svc))
		r.Put("/{id}", updateHandler(svc))
		r.Delete("/{id}", deleteHandler(svc))
		r.Post("/{id}/image", imageUploadHandler(imgSvc))
	})
}

func listHandler(svc Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		params := ListParams{
			Cursor:     r.URL.Query().Get("cursor"),
			Limit:      limit,
			RoastLevel: r.URL.Query().Get("roast_level"),
		}

		resp, err := svc.List(r.Context(), params)
		if err != nil {
			apimiddleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to list products")
			return
		}

		writeJSON(w, http.StatusOK, resp)
	}
}

func getHandler(svc Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idOrSlug := chi.URLParam(r, "id")

		product, err := svc.Get(r.Context(), idOrSlug)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				apimiddleware.WriteError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "product not found")
				return
			}
			apimiddleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to get product")
			return
		}

		writeJSON(w, http.StatusOK, product)
	}
}

func createHandler(svc Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateProductRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "invalid request body")
			return
		}

		product, err := svc.Create(r.Context(), req)
		if err != nil {
			writeServiceError(w, err)
			return
		}

		writeJSON(w, http.StatusCreated, product)
	}
}

func updateHandler(svc Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_ID", "invalid product ID")
			return
		}

		var req UpdateProductRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "invalid request body")
			return
		}

		product, err := svc.Update(r.Context(), id, req)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				apimiddleware.WriteError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "product not found")
				return
			}
			writeServiceError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, product)
	}
}

func deleteHandler(svc Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_ID", "invalid product ID")
			return
		}

		if err := svc.Delete(r.Context(), id); err != nil {
			if errors.Is(err, ErrNotFound) {
				apimiddleware.WriteError(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", "product not found")
				return
			}
			apimiddleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to delete product")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func imageUploadHandler(imgSvc ImageService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_ID", "invalid product ID")
			return
		}

		var body struct {
			ContentType string `json:"content_type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_BODY", "invalid request body")
			return
		}

		uploadURL, imageURL, err := imgSvc.PresignUpload(r.Context(), id, body.ContentType)
		if err != nil {
			writeServiceError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"upload_url": uploadURL,
			"image_url":  imageURL,
		})
	}
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidRoastLevel):
		apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_ROAST_LEVEL", err.Error())
	case errors.Is(err, ErrInvalidPrice):
		apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_PRICE", err.Error())
	case errors.Is(err, ErrInvalidSlug):
		apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_SLUG", err.Error())
	case errors.Is(err, ErrMissingField):
		apimiddleware.WriteError(w, http.StatusBadRequest, "MISSING_FIELD", err.Error())
	case errors.Is(err, ErrContentType):
		apimiddleware.WriteError(w, http.StatusBadRequest, "INVALID_CONTENT_TYPE", err.Error())
	default:
		apimiddleware.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}
