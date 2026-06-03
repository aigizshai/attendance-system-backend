package models

import "time"

type UserRole string

const (
	RoleStudent UserRole = "student"
	RoleTeacher UserRole = "teacher"
	RoleAdmin   UserRole = "admin"
)

type User struct {
	ID           int       `db:"id" json:"id"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	FullName     string    `db:"full_name" json:"full_name"`
	Role         UserRole  `db:"role" json:"role"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type Student struct {
	ID             int    `db:"id" json:"id"`
	StudentCard    string `db:"student_card" json:"student_card"`
	GroupID        int    `db:"group_id" json:"group_id"`
	EnrollmentYear int    `db:"enrollment_year" json:"enrollment_year"`
}

type Teacher struct {
	ID         int    `db:"id" json:"id"`
	Department string `db:"department" json:"department"`
}

type Group struct {
	ID             int    `db:"id" json:"id"`
	Name           string `db:"name" json:"name"`
	Specialization string `db:"specialization" json:"specialization"`
}
type StudentWithUser struct {
	Student
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}
