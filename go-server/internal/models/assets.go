package models

import "time"

type Asset struct {
	AssetID      int64      `json:"asset_id" db:"asset_id"`
	UserID       int64      `json:"user_id" db:"user_id"`
	AssetName    string     `json:"asset_name" db:"asset_name"`
	Category     *string    `json:"category,omitempty" db:"category"`
	Description  *string    `json:"description,omitempty" db:"description"`
	PurchaseDate *time.Time `json:"purchase_date,omitempty" db:"purchase_date"`
}
