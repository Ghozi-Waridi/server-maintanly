package models

import "time"

type MaintenanceTask struct {
	TaskID            int64      `json:"task_id"`
	AssetID           int64      `json:"asset_id"`
	TaskName          string     `json:"task_name"`
	FrequencyDays     int        `json:"frequency_days"`
	LastCompleteddate *time.Time `json:"last_completed_date,omitempty"`
	Notes             *string    `json:"notes,omitempty"`
}
