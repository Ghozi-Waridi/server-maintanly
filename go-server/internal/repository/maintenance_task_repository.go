package repository

import (
	"context"
	"database/sql"
	"fmt"
	"go-server/internal/models"
)

type MaintenanceTaskRepository interface {
	Create(ctx context.Context, task *models.MaintenanceTask) error
	GetByID(ctx context.Context, id int64) (*models.MaintenanceTask, error)
	GetByAssetID(ctx context.Context, assetID int64) ([]*models.MaintenanceTask, error)
	GetAll(ctx context.Context) ([]*models.MaintenanceTask, error)
	Update(ctx context.Context, task *models.MaintenanceTask) error
	Delete(ctx context.Context, id int64) error
	UpdateLastCompletedDate(ctx context.Context, taskID int64, date string) error
}

type maintenanceTaskRepository struct {
	db *sql.DB
}

func NewMaintenanceTaskRepository(db *sql.DB) MaintenanceTaskRepository {
	return &maintenanceTaskRepository{db: db}
}

func (r *maintenanceTaskRepository) Create(ctx context.Context, task *models.MaintenanceTask) error {
	query := `
		INSERT INTO Maintenance_Tasks (asset_id, task_name, frequency_days, last_completed_date, notes) 
		VALUES (?, ?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(ctx, query,
		task.AssetID,
		task.TaskName,
		task.FrequencyDays,
		task.LastCompletedDate,
		task.Notes,
	)
	if err != nil {
		return fmt.Errorf("failed to create maintenance task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	task.TaskID = id
	return nil
}

func (r *maintenanceTaskRepository) GetByID(ctx context.Context, id int64) (*models.MaintenanceTask, error) {
	query := `
		SELECT task_id, asset_id, task_name, frequency_days, last_completed_date, notes 
		FROM Maintenance_Tasks 
		WHERE task_id = ?
	`
	task := &models.MaintenanceTask{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&task.TaskID,
		&task.AssetID,
		&task.TaskName,
		&task.FrequencyDays,
		&task.LastCompletedDate,
		&task.Notes,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("maintenance task not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance task: %w", err)
	}

	return task, nil
}

func (r *maintenanceTaskRepository) GetByAssetID(ctx context.Context, assetID int64) ([]*models.MaintenanceTask, error) {
	query := `
		SELECT task_id, asset_id, task_name, frequency_days, last_completed_date, notes 
		FROM Maintenance_Tasks 
		WHERE asset_id = ?
		ORDER BY task_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query, assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance tasks by asset: %w", err)
	}
	defer rows.Close()

	var tasks []*models.MaintenanceTask
	for rows.Next() {
		task := &models.MaintenanceTask{}
		err := rows.Scan(
			&task.TaskID,
			&task.AssetID,
			&task.TaskName,
			&task.FrequencyDays,
			&task.LastCompletedDate,
			&task.Notes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan maintenance task: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (r *maintenanceTaskRepository) GetAll(ctx context.Context) ([]*models.MaintenanceTask, error) {
	query := `
		SELECT task_id, asset_id, task_name, frequency_days, last_completed_date, notes 
		FROM Maintenance_Tasks
		ORDER BY task_name ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all maintenance tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*models.MaintenanceTask
	for rows.Next() {
		task := &models.MaintenanceTask{}
		err := rows.Scan(
			&task.TaskID,
			&task.AssetID,
			&task.TaskName,
			&task.FrequencyDays,
			&task.LastCompletedDate,
			&task.Notes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan maintenance task: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (r *maintenanceTaskRepository) Update(ctx context.Context, task *models.MaintenanceTask) error {
	query := `
		UPDATE Maintenance_Tasks 
		SET task_name = ?, frequency_days = ?, last_completed_date = ?, notes = ?
		WHERE task_id = ?
	`
	result, err := r.db.ExecContext(ctx, query,
		task.TaskName,
		task.FrequencyDays,
		task.LastCompletedDate,
		task.Notes,
		task.TaskID,
	)
	if err != nil {
		return fmt.Errorf("failed to update maintenance task: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("maintenance task not found")
	}

	return nil
}

func (r *maintenanceTaskRepository) UpdateLastCompletedDate(ctx context.Context, taskID int64, date string) error {
	query := `
		UPDATE Maintenance_Tasks 
		SET last_completed_date = ?
		WHERE task_id = ?
	`
	result, err := r.db.ExecContext(ctx, query, date, taskID)
	if err != nil {
		return fmt.Errorf("failed to update last completed date: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("maintenance task not found")
	}

	return nil
}

func (r *maintenanceTaskRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM Maintenance_Tasks WHERE task_id = ?`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete maintenance task: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("maintenance task not found")
	}

	return nil
}
