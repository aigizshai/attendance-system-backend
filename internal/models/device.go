package models

import "time"

type Device struct {
	ID              int       `db:"id" json:"id"`
	UserID          int       `db:"user_id" json:"user_id"`
	FingerprintHash string    `db:"fingerprint_hash" json:"fingerprint_hash"`
	DeviceType      *string   `db:"device_type" json:"device_type,omitempty"`
	FirstSeen       time.Time `db:"first_seen" json:"first_seen"`
	LastSeen        time.Time `db:"last_seen" json:"last_seen"`
	Confirmed       bool      `db:"confirmed" json:"confirmed"`
}

type LoginHistory struct {
	ID              int       `db:"id" json:"id"`
	UserID          int       `db:"user_id" json:"user_id"`
	FingerprintHash *string   `db:"fingerprint_hash" json:"fingerprint_hash,omitempty"`
	LoginTime       time.Time `db:"login_time" json:"login_time"`
	IPAddress       *string   `db:"ip_address" json:"ip_address,omitempty"`
	Success         bool      `db:"success" json:"success"`
}

type Session struct {
	ID              int       `db:"id" json:"id"`
	UserID          int       `db:"user_id" json:"user_id"`
	TokenHash       string    `db:"token_hash" json:"-"`
	FingerprintHash string    `db:"fingerprint_hash" json:"fingerprint_hash"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
	ExpiresAt       time.Time `db:"expires_at" json:"expires_at"`
	Active          bool      `db:"active" json:"active"`
}
