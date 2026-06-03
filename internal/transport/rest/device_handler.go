package rest

import (
	"attendance-system-backend/internal/service"
	"attendance-system-backend/internal/transport/rest/middlewares"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type DeviceHandler struct {
	service *service.DeviceService
}

func NewDeviceHandler(s *service.DeviceService) *DeviceHandler {
	return &DeviceHandler{service: s}
}

func (h *DeviceHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, _ := middlewares.GetUserClaims(r.Context())
	devices, err := h.service.ListUserDevices(r.Context(), claims.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(devices)
}

func (h *DeviceHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	claims, ok := middlewares.GetUserClaims(r.Context())
	if !ok || claims.Role != "admin" {
		http.Error(w, "only admin can confirm devices", http.StatusForbidden)
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid device id", http.StatusBadRequest)
		return
	}
	if err := h.service.ConfirmDevice(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "confirmed"})
}

// ListAllDevices - для администратора: список всех устройств
func (h *DeviceHandler) ListAllDevices(w http.ResponseWriter, r *http.Request) {
	claims, ok := middlewares.GetUserClaims(r.Context())
	if !ok || claims.Role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	devices, err := h.service.ListAllDevices(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(devices)
}

// DeleteDevice - для администратора: удаление устройства
func (h *DeviceHandler) DeleteDevice(w http.ResponseWriter, r *http.Request) {
	claims, ok := middlewares.GetUserClaims(r.Context())
	if !ok || claims.Role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid device id", http.StatusBadRequest)
		return
	}
	if err := h.service.DeleteDevice(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}
