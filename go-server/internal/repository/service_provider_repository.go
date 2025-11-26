package repository

import (
	"context"
	"database/sql"
	"fmt"
	"go-server/internal/models"
)

type ServiceProviderRepository interface {
	Create(ctx context.Context, provider *models.ServiceProvider) error
	GetByID(ctx context.Context, id int64) (*models.ServiceProvider, error)
	GetByUserID(ctx context.Context, userID int64) ([]*models.ServiceProvider, error)
	GetAll(ctx context.Context) ([]*models.ServiceProvider, error)
	Update(ctx context.Context, provider *models.ServiceProvider) error
	Delete(ctx context.Context, id int64) error
}

type serviceProviderRepository struct {
	db *sql.DB
}

func NewServiceProviderRepository(db *sql.DB) ServiceProviderRepository {
	return &serviceProviderRepository{db: db}
}

func (r *serviceProviderRepository) Create(ctx context.Context, provider *models.ServiceProvider) error {
	query := `
		INSERT INTO Service_Providers (user_id, provider_name, phone_number, address, category) 
		VALUES (?, ?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(ctx, query,
		provider.UserID,
		provider.ProviderName,
		provider.PhoneNumber,
		provider.Address,
		provider.Category,
	)
	if err != nil {
		return fmt.Errorf("failed to create service provider: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	provider.ProviderID = id
	return nil
}

func (r *serviceProviderRepository) GetByID(ctx context.Context, id int64) (*models.ServiceProvider, error) {
	query := `
		SELECT provider_id, user_id, provider_name, phone_number, address, category 
		FROM Service_Providers 
		WHERE provider_id = ?
	`
	provider := &models.ServiceProvider{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&provider.ProviderID,
		&provider.UserID,
		&provider.ProviderName,
		&provider.PhoneNumber,
		&provider.Address,
		&provider.Category,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("service provider not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get service provider: %w", err)
	}

	return provider, nil
}

func (r *serviceProviderRepository) GetByUserID(ctx context.Context, userID int64) ([]*models.ServiceProvider, error) {
	query := `
		SELECT provider_id, user_id, provider_name, phone_number, address, category 
		FROM Service_Providers 
		WHERE user_id = ?
		ORDER BY provider_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get service providers by user: %w", err)
	}
	defer rows.Close()

	var providers []*models.ServiceProvider
	for rows.Next() {
		provider := &models.ServiceProvider{}
		err := rows.Scan(
			&provider.ProviderID,
			&provider.UserID,
			&provider.ProviderName,
			&provider.PhoneNumber,
			&provider.Address,
			&provider.Category,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan service provider: %w", err)
		}
		providers = append(providers, provider)
	}

	return providers, nil
}

func (r *serviceProviderRepository) GetAll(ctx context.Context) ([]*models.ServiceProvider, error) {
	query := `
		SELECT provider_id, user_id, provider_name, phone_number, address, category 
		FROM Service_Providers
		ORDER BY provider_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all service providers: %w", err)
	}
	defer rows.Close()

	var providers []*models.ServiceProvider
	for rows.Next() {
		provider := &models.ServiceProvider{}
		err := rows.Scan(
			&provider.ProviderID,
			&provider.UserID,
			&provider.ProviderName,
			&provider.PhoneNumber,
			&provider.Address,
			&provider.Category,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan service provider: %w", err)
		}
		providers = append(providers, provider)
	}

	return providers, nil
}

func (r *serviceProviderRepository) Update(ctx context.Context, provider *models.ServiceProvider) error {
	query := `
		UPDATE Service_Providers 
		SET provider_name = ?, phone_number = ?, address = ?, category = ?
		WHERE provider_id = ?
	`
	result, err := r.db.ExecContext(ctx, query,
		provider.ProviderName,
		provider.PhoneNumber,
		provider.Address,
		provider.Category,
		provider.ProviderID,
	)
	if err != nil {
		return fmt.Errorf("failed to update service provider: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("service provider not found")
	}

	return nil
}

func (r *serviceProviderRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM Service_Providers WHERE provider_id = ?`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete service provider: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("service provider not found")
	}

	return nil
}
