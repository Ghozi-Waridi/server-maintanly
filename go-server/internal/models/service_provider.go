package models

type ServiceProvider struct {
	ProviderID   int64   `json:"provider_id"`
	UserID       int64   `json:"user_id"`
	ProviderName string  `json:"provider_name"`
	PhoneNumber  *string `json:"phone_number,omitempty"`
	Address      *string `json:"address,omitempty"`
	Category     *string `json:"category,omitempty"`
}
