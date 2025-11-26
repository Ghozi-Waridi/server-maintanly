package models

import "time"

type MaintenanceLog struct {
	LogID          int64     `json:"log_id" db:"log_id"`
	TaskID         int64     `json:"task_id" db:"task_id"`
	ProviderID     *int64    `json:"provider_id,omitempty" db:"provider_id"`
	CompletionDate time.Time `json:"completion_date" db:"completion_date"`
	Cost           float64   `json:"cost" db:"cost"`
	LogNotes       *string   `json:"log_notes,omitempty" db:"log_notes"`
}
