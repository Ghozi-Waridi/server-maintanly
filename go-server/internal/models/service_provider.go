package models

type ServiceProvider struct {
	ProviderID   int64   `json:"provider_id" db:"provider_id"`
	UserID       int64   `json:"user_id" db:"user_id"`
	ProviderName string  `json:"provider_name" db:"provider_name"`
	PhoneNumber  *string `json:"phone_number,omitempty" db:"phone_number"`
	Address      *string `json:"address,omitempty" db:"address"`
	Category     *string `json:"category,omitempty" db:"category"`
}
