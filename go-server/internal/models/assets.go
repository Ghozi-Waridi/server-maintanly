package models

import "time"

type Asset struct {
	AssetsID      int64      `json:"assets_id"`
	UserID        int64      `json:"user_id"`
	AssetName     string     `json:"asset_name"`
	Category      *string    `json:"category,omitempty"`
	Description   *string    `json:"description,omitempty"`
	PusrchaseDate *time.Time `json:"purchase_date,omitempty"`
}
