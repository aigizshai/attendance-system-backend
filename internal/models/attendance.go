package models

import "time"

type AttendanceStatus string

const (
	StatusPresent AttendanceStatus = "present"
	StatusLate    AttendanceStatus = "late"
	StatusAbsent  AttendanceStatus = "absent"
)

type Attendance struct {
	ID         int              `db:"id" json:"id"`
	StudentID  int              `db:"student_id" json:"student_id"`
	ScheduleID int              `db:"schedule_id" json:"schedule_id"`
	Status     AttendanceStatus `db:"status" json:"status"`
	MarkedAt   time.Time        `db:"marked_at" json:"marked_at"`
	IPAddress  *string          `db:"ip_address" json:"ip_address,omitempty"`
	APMAC      *string          `db:"ap_mac" json:"ap_mac,omitempty"`
}

type AttendanceWithStudent struct {
	Attendance
	StudentFullName string `json:"student_full_name"`
	StudentCard     string `json:"student_card"`
}
