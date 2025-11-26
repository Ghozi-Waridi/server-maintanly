package models

import "time"

type MaintenanceTask struct {
	TaskID            int64      `json:"task_id" db:"task_id"`
	AssetID           int64      `json:"asset_id" db:"asset_id"`
	TaskName          string     `json:"task_name" db:"task_name"`
	FrequencyDays     int        `json:"frequency_days" db:"frequency_days"`
	LastCompletedDate *time.Time `json:"last_completed_date,omitempty" db:"last_completed_date"`
	Notes             *string    `json:"notes,omitempty" db:"notes"`
}
