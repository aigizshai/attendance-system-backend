package rest

import (
	"attendance-system-backend/internal/service"
	"attendance-system-backend/internal/transport/rest/middlewares"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"
)

type ScheduleHandler struct {
	service *service.ScheduleService
}

func NewScheduleHandler(s *service.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{service: s}
}

func (h *ScheduleHandler) Current(w http.ResponseWriter, r *http.Request) {
	claims, ok := middlewares.GetUserClaims(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	schedule, err := h.service.GetCurrentScheduleForStudent(r.Context(), claims.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(schedule)
}

func (h *ScheduleHandler) ByDate(w http.ResponseWriter, r *http.Request) {
	claims, _ := middlewares.GetUserClaims(r.Context())
	dateStr := r.URL.Query().Get("date")
	if dateStr == "" {
		http.Error(w, "date parameter required", http.StatusBadRequest)
		return
	}
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "invalid date format, use YYYY-MM-DD", http.StatusBadRequest)
		return
	}
	schedules, err := h.service.GetScheduleByDate(r.Context(), claims.UserID, date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(schedules)
}

func (h *ScheduleHandler) ImportICS(w http.ResponseWriter, r *http.Request) {
	claims, ok := middlewares.GetUserClaims(r.Context())
	if !ok || (claims.Role != "admin" && claims.Role != "teacher") {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		http.Error(w, "failed to parse form", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	groupIDStr := r.FormValue("group_id")
	if groupIDStr == "" {
		http.Error(w, "group_id required", http.StatusBadRequest)
		return
	}
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		http.Error(w, "invalid group_id", http.StatusBadRequest)
		return
	}
	// Читаем содержимое
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read file", http.StatusInternalServerError)
		return
	}
	affected, err := h.service.ImportICS(r.Context(), claims.UserID, groupID, header.Filename, fileBytes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":           "imported",
		"records_affected": affected,
	})
}
