package models

import "time"

type MaintenanceLogs struct {
	LogID          int64     `json:"log_id"`
	TaskID         int64     `json:"task_id"`
	ProviderID     *int64    `json:"provider_id"`
	CompletionDate time.Time `json:"completion_date"`
	Cost           float64   `json:"cost"`
	LogNotes       *string   `json:"log_notes,omitempty"`
}
