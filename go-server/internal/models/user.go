package models

import "time"

type User struct {
	UserID                 int64     `json:"user_id" db:"user_id"`
	FullName               string    `json:"full_name" db:"full_name"`
	Email                  string    `json:"email" db:"email"`
	PasswordHash           string    `json:"-" db:"password_hash"`
	CreatedAt              time.Time `json:"created_at" db:"created_at"`
	ReminderPreferenceDays int       `json:"reminder_preference_days" db:"reminder_preference_days"`
}
