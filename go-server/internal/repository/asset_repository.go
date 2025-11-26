package repository

import (
	"context"
	"database/sql"
	"fmt"
	"go-server/internal/models"
)

type AssetRepository interface {
	Create(ctx context.Context, asset *models.Asset) error
	GetByID(ctx context.Context, id int64) (*models.Asset, error)
	GetByUserID(ctx context.Context, userID int64) ([]*models.Asset, error)
	GetAll(ctx context.Context) ([]*models.Asset, error)
	Update(ctx context.Context, asset *models.Asset) error
	Delete(ctx context.Context, id int64) error
}

type assetRepository struct {
	db *sql.DB
}

func NewAssetRepository(db *sql.DB) AssetRepository {
	return &assetRepository{db: db}
}

func (r *assetRepository) Create(ctx context.Context, asset *models.Asset) error {
	query := `
		INSERT INTO Assets (user_id, asset_name, 			category, description, purchase_date) 
		VALUES (?, ?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(ctx, query,
		asset.UserID,
		asset.AssetName,
		asset.Category,
		asset.Description,
		asset.PurchaseDate,
	)
	if err != nil {
		return fmt.Errorf("failed to create asset: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	asset.AssetID = id
	return nil
}

func (r *assetRepository) GetByID(ctx context.Context, id int64) (*models.Asset, error) {
	query := `
		SELECT asset_id, user_id, asset_name, category, description, purchase_date 
		FROM Assets 
		WHERE asset_id = ?
	`
	asset := &models.Asset{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&asset.AssetID,
		&asset.UserID,
		&asset.AssetName,
		&asset.Category,
		&asset.Description,
		&asset.PurchaseDate,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("asset not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get asset: %w", err)
	}

	return asset, nil
}

func (r *assetRepository) GetByUserID(ctx context.Context, userID int64) ([]*models.Asset, error) {
	query := `
		SELECT asset_id, user_id, asset_name, category, description, purchase_date 
		FROM Assets 
		WHERE user_id = ?
		ORDER BY asset_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get assets by user: %w", err)
	}
	defer rows.Close()

	var assets []*models.Asset
	for rows.Next() {
		asset := &models.Asset{}
		err := rows.Scan(
			&asset.AssetID,
			&asset.UserID,
			&asset.AssetName,
			&asset.Category,
			&asset.Description,
			&asset.PurchaseDate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan asset: %w", err)
		}
		assets = append(assets, asset)
	}

	return assets, nil
}

func (r *assetRepository) GetAll(ctx context.Context) ([]*models.Asset, error) {
	query := `
		SELECT asset_id, user_id, asset_name, category, description, purchase_date 
		FROM Assets
		ORDER BY asset_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all assets: %w", err)
	}
	defer rows.Close()

	var assets []*models.Asset
	for rows.Next() {
		asset := &models.Asset{}
		err := rows.Scan(
			&asset.AssetID,
			&asset.UserID,
			&asset.AssetName,
			&asset.Category,
			&asset.Description,
			&asset.PurchaseDate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan asset: %w", err)
		}
		assets = append(assets, asset)
	}

	return assets, nil
}

func (r *assetRepository) Update(ctx context.Context, asset *models.Asset) error {
	query := `
		UPDATE Assets 
		SET asset_name = ?, category = ?, description = ?, purchase_date = ?
		WHERE asset_id = ?
	`
	result, err := r.db.ExecContext(ctx, query,
		asset.AssetName,
		asset.Category,
		asset.Description,
		asset.PurchaseDate,
		asset.AssetID,
	)
	if err != nil {
		return fmt.Errorf("failed to update asset: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("asset not found")
	}

	return nil
}

func (r *assetRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM Assets WHERE asset_id = ?`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete asset: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("asset not found")
	}

	return nil
}
