package models

import "time"

type Discipline struct {
	ID   int    `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

type Schedule struct {
	ID           int       `db:"id" json:"id"`
	GroupID      int       `db:"group_id" json:"group_id"`
	DisciplineID int       `db:"discipline_id" json:"discipline_id"`
	TeacherName  *string   `db:"teacher_name" json:"teacher_name,omitempty"`
	Room         string    `db:"room" json:"room"`
	Date         time.Time `db:"date" json:"date"`             // дата занятия
	StartTime    time.Time `db:"start_time" json:"start_time"` // полная временная метка
	EndTime      time.Time `db:"end_time" json:"end_time"`
}

type ScheduleImport struct {
	ID              int       `db:"id" json:"id"`
	UploadedBy      int       `db:"uploaded_by" json:"uploaded_by"`
	Filename        string    `db:"filename" json:"filename"`
	ImportDate      time.Time `db:"import_date" json:"import_date"`
	RecordsAffected int       `db:"records_affected" json:"records_affected"`
	Status          string    `db:"status" json:"status"`
}
