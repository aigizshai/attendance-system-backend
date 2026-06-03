package rest

import (
	"attendance-system-backend/internal/models"
	"attendance-system-backend/internal/service"
	"attendance-system-backend/internal/transport/rest/middlewares"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type TeacherHandler struct {
	service *service.TeacherService
}

func NewTeacherHandler(s *service.TeacherService) *TeacherHandler {
	return &TeacherHandler{service: s}
}

func (h *TeacherHandler) GetGroups(w http.ResponseWriter, r *http.Request) {
	claims, ok := middlewares.GetUserClaims(r.Context())
	if !ok || claims.Role != "teacher" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	groups, err := h.service.GetTeacherGroups(r.Context(), claims.UserID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(groups)
}

func (h *TeacherHandler) GetGroupStudents(w http.ResponseWriter, r *http.Request) {
	groupIDStr := chi.URLParam(r, "id")
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}
	students, err := h.service.GetGroupStudents(r.Context(), groupID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(students)
}

func (h *TeacherHandler) GetGroupSchedules(w http.ResponseWriter, r *http.Request) {
	groupIDStr := chi.URLParam(r, "id")
	groupID, err := strconv.Atoi(groupIDStr)
	if err != nil {
		http.Error(w, "invalid group id", http.StatusBadRequest)
		return
	}
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	var from, to time.Time
	if fromStr != "" {
		from, _ = time.Parse("2006-01-02", fromStr)
	} else {
		from = time.Now().AddDate(0, -1, 0)
	}
	if toStr != "" {
		to, _ = time.Parse("2006-01-02", toStr)
	} else {
		to = time.Now().AddDate(0, 3, 0)
	}
	schedules, err := h.service.GetGroupSchedules(r.Context(), groupID, from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(schedules)
}

func (h *TeacherHandler) GetAttendanceBySchedule(w http.ResponseWriter, r *http.Request) {
	scheduleIDStr := chi.URLParam(r, "scheduleId")
	scheduleID, err := strconv.Atoi(scheduleIDStr)
	if err != nil {
		http.Error(w, "invalid schedule id", http.StatusBadRequest)
		return
	}
	attendance, err := h.service.GetAttendanceBySchedule(r.Context(), scheduleID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(attendance)
}

func (h *TeacherHandler) UpdateAttendanceStatus(w http.ResponseWriter, r *http.Request) {
	attendanceIDStr := chi.URLParam(r, "id")
	attendanceID, err := strconv.Atoi(attendanceIDStr)
	if err != nil {
		http.Error(w, "invalid attendance id", http.StatusBadRequest)
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	status := models.AttendanceStatus(req.Status)
	if status != models.StatusPresent && status != models.StatusLate && status != models.StatusAbsent {
		http.Error(w, "invalid status", http.StatusBadRequest)
		return
	}
	err = h.service.UpdateAttendanceStatus(r.Context(), attendanceID, status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}
