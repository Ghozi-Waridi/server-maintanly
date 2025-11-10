package models

import "time"

type User struct {
	UserID                 int64     `json:"user_id"`
	FullName               string    `json:"full_name"`
	Email                  string    `json:"email"`
	PasswordHash           string    `json:"-"`
	CreatedAt              time.Time `json:"created_at"`
	ReminderPreferenceDays int       `json:"reminder_preference_days"`
}
