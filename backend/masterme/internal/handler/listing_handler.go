package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	authmiddleware "github.com/Qwantum911/masterme/internal/middleware"
	"github.com/Qwantum911/masterme/internal/model"
	"github.com/Qwantum911/masterme/internal/repository"
	"github.com/Qwantum911/masterme/internal/service"
)

type ListingHandler struct {
	listings *service.ListingService
}

func NewListingHandler(listings *service.ListingService) *ListingHandler {
	return &ListingHandler{listings: listings}
}

func (h *ListingHandler) RegisterRoutes(r chi.Router) {
	r.Get("/listings", h.GetAll)
	r.Get("/listings/{id}", h.GetByID)
	r.Post("/listings", h.Create)
	r.Put("/listings/{id}", h.Update)
	r.Delete("/listings/{id}", h.Delete)
}

func (h *ListingHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	filter := model.ListingFilter{
		City:     r.URL.Query().Get("city"),
		Category: r.URL.Query().Get("category"),
		District: r.URL.Query().Get("district"),
	}

	// парсим limit
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			filter.Limit = limit
		}
	}

	// парсим offset
	if offsetStr := r.URL.Query().Get("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil && offset >= 0 {
			filter.Offset = offset
		}
	}

	listings, err := h.listings.GetAll(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, listingResponsesFromModels(listings))
}
func (h *ListingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	listing, err := h.listings.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrListingNotFound) {
			writeError(w, http.StatusNotFound, "listing not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, listingResponseFromModel(listing))
}

func (h *ListingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, err := authmiddleware.UserIDFromCtx(r.Context())
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req model.CreateListingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	listing, err := h.listings.Create(r.Context(), userID, req)
	if err != nil {
		log.Println("create listing error:", err)
		if errors.Is(err, service.ErrInvalidListingCategory) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, listingResponseFromModel(listing))
}

func (h *ListingHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, err := authmiddleware.UserIDFromCtx(r.Context())
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req model.UpdateListingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	listing, err := h.listings.Update(r.Context(), userID, id, req)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrListingNotFound):
			writeError(w, http.StatusNotFound, "listing not found")
		case errors.Is(err, service.ErrNotListingOwner):
			writeError(w, http.StatusForbidden, err.Error())
		case errors.Is(err, service.ErrInvalidListingCategory):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, listingResponseFromModel(listing))
}

func (h *ListingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, err := authmiddleware.UserIDFromCtx(r.Context())
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.listings.Delete(r.Context(), userID, id); err != nil {
		switch {
		case errors.Is(err, repository.ErrListingNotFound):
			writeError(w, http.StatusNotFound, "listing not found")
		case errors.Is(err, service.ErrNotListingOwner):
			writeError(w, http.StatusForbidden, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func listingResponseFromModel(l *model.Listing) model.ListingResponse {
	var photos []string
	if l.Photos != nil {
		photos = l.Photos
	} else {
		photos = []string{}
	}
	return model.ListingResponse{
		ID:          l.ID,
		UserID:      l.UserID,
		Title:       l.Title,
		Description: l.Description,
		Category:    l.Category,
		City:        l.City,
		District:    l.District,
		Photos:      photos,
		IsActive:    l.IsActive,
		CreatedAt:   l.CreatedAt,
	}
}

func listingResponsesFromModels(listings []*model.Listing) []model.ListingResponse {
	out := make([]model.ListingResponse, 0, len(listings))
	for _, l := range listings {
		if l != nil {
			out = append(out, listingResponseFromModel(l))
		}
	}
	return out
}
