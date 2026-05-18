package rest

import (
	"attendance-system-backend/internal/service"
	"attendance-system-backend/internal/transport/dto"
	"attendance-system-backend/internal/transport/rest/middlewares"
	"encoding/json"
	"net/http"
	"strconv"
)

type AttendanceHandler struct {
	service *service.AttendanceService
}

func NewAttendanceHandler(s *service.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{service: s}
}

func (h *AttendanceHandler) Mark(w http.ResponseWriter, r *http.Request) {
	claims, ok := middlewares.GetUserClaims(r.Context())
	if !ok || claims.Role != "student" {
		http.Error(w, "only students can mark attendance", http.StatusForbidden)
		return
	}
	var req dto.MarkAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	apMAC := middlewares.GetAPMAC(r.Context())
	ip := r.RemoteAddr
	err := h.service.MarkAttendance(r.Context(), claims.UserID, req.ScheduleID, apMAC, ip)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "marked"})
}

func (h *AttendanceHandler) History(w http.ResponseWriter, r *http.Request) {
	claims, _ := middlewares.GetUserClaims(r.Context())
	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	history, err := h.service.GetHistoryForStudent(r.Context(), claims.UserID, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(history)
}
