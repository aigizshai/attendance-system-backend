package rest

import (
	"attendance-system-backend/internal/models"
	"attendance-system-backend/internal/repository"
	"attendance-system-backend/internal/utils"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type AdminHandler struct {
	scheduleRepo   repository.ScheduleRepository
	disciplineRepo repository.DisciplineRepository // нужно создать интерфейс и реализацию
	userRepo       repository.UserRepository
}

func NewAdminHandler(scheduleRepo repository.ScheduleRepository, disciplineRepo repository.DisciplineRepository, userRepo repository.UserRepository) *AdminHandler {
	return &AdminHandler{
		scheduleRepo:   scheduleRepo,
		disciplineRepo: disciplineRepo,
		userRepo:       userRepo,
	}
}

// GET /api/groups (для админа)
func (h *AdminHandler) ListGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := h.userRepo.ListGroups(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(groups)
}

// GET /api/disciplines
func (h *AdminHandler) ListDisciplines(w http.ResponseWriter, r *http.Request) {
	disciplines, err := h.disciplineRepo.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(disciplines)
}

// POST /api/disciplines
func (h *AdminHandler) CreateDiscipline(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	disc := &models.Discipline{Name: req.Name}
	if err := h.disciplineRepo.Create(r.Context(), disc); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(disc)
}

// CRUD для расписания (админ)
func (h *AdminHandler) ListSchedules(w http.ResponseWriter, r *http.Request) {
	groupIDStr := r.URL.Query().Get("group_id")
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	var groupID int
	var from, to time.Time
	if groupIDStr != "" {
		groupID, _ = strconv.Atoi(groupIDStr)
	}
	if fromStr != "" {
		from, _ = time.Parse("2006-01-02", fromStr)
	}
	if toStr != "" {
		to, _ = time.Parse("2006-01-02", toStr)
	}
	// Логика фильтрации – можно передать в репозиторий
	schedules, err := h.scheduleRepo.GetFiltered(r.Context(), groupID, from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(schedules)
}

func (h *AdminHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	var sch models.Schedule
	if err := json.NewDecoder(r.Body).Decode(&sch); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := h.scheduleRepo.Create(r.Context(), &sch); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sch)
}

func (h *AdminHandler) UpdateSchedule(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if err := h.scheduleRepo.UpdatePartial(r.Context(), id, updates); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

func (h *AdminHandler) DeleteSchedule(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.scheduleRepo.Delete(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AdminHandler) ImportUsersCSV(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file required", http.StatusBadRequest)
		return
	}
	defer file.Close()
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		http.Error(w, "invalid CSV", http.StatusBadRequest)
		return
	}
	imported := 0
	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) < 7 {
			continue
		}
		email := record[0]
		password := record[1]
		fullName := record[2]
		role := record[3]
		studentCard := record[4]
		groupID, _ := strconv.Atoi(record[5])
		department := record[6]

		hash, err := utils.HashPassword(password)
		if err != nil {
			continue
		}
		user := &models.User{
			Email:        email,
			PasswordHash: hash,
			FullName:     fullName,
			Role:         models.UserRole(role),
		}
		if err := h.userRepo.Create(r.Context(), user); err != nil {
			continue
		}
		if role == "student" {
			student := &models.Student{
				ID:             user.ID,
				StudentCard:    studentCard,
				GroupID:        groupID,
				EnrollmentYear: time.Now().Year(),
			}
			if err := h.userRepo.CreateStudent(r.Context(), student); err != nil {
				continue
			}
		} else if role == "teacher" {
			teacher := &models.Teacher{
				ID:         user.ID,
				Department: department,
			}
			if err := h.userRepo.CreateTeacher(r.Context(), teacher); err != nil {
				continue
			}
		}
		imported++
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"imported": imported})
}
