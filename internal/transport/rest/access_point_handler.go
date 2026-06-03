package rest

import (
	"attendance-system-backend/internal/models"
	"attendance-system-backend/internal/repository"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type AccessPointHandler struct {
	repo repository.AccessPointRepository
}

func NewAccessPointHandler(repo repository.AccessPointRepository) *AccessPointHandler {
	return &AccessPointHandler{repo: repo}
}

func (h *AccessPointHandler) List(w http.ResponseWriter, r *http.Request) {
	points, err := h.repo.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(points)
}

func (h *AccessPointHandler) Create(w http.ResponseWriter, r *http.Request) {
	var ap models.AccessPoint
	if err := json.NewDecoder(r.Body).Decode(&ap); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := h.repo.Create(r.Context(), &ap); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ap)
}

func (h *AccessPointHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var ap models.AccessPoint
	if err := json.NewDecoder(r.Body).Decode(&ap); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	ap.ID = id
	if err := h.repo.Update(r.Context(), &ap); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(ap)
}

func (h *AccessPointHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
