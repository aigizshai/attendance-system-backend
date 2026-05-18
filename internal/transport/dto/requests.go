package dto

type LoginRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	Fingerprint string `json:"fingerprint"`
}

type MarkAttendanceRequest struct {
	ScheduleID int `json:"schedule_id,omitempty"` // если фронт не выбирает, то можно не передавать
}
