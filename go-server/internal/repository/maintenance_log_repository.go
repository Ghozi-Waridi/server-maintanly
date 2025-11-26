package repository

import (
	"context"
	"database/sql"
	"fmt"
	"go-server/internal/models"
)

type MaintenanceLogRepository interface {
	Create(ctx context.Context, log *models.MaintenanceLog) error
	GetByID(ctx context.Context, id int64) (*models.MaintenanceLog, error)
	GetByTaskID(ctx context.Context, taskID int64) ([]*models.MaintenanceLog, error)
	GetAll(ctx context.Context) ([]*models.MaintenanceLog, error)
	Update(ctx context.Context, log *models.MaintenanceLog) error
	Delete(ctx context.Context, id int64) error
}

type maintenanceLogRepository struct {
	db *sql.DB
}

func NewMaintenanceLogRepository(db *sql.DB) MaintenanceLogRepository {
	return &maintenanceLogRepository{db: db}
}

func (r *maintenanceLogRepository) Create(ctx context.Context, log *models.MaintenanceLog) error {
	query := `
		INSERT INTO Maintenance_Logs (task_id, provider_id, completion_date, cost, log_notes) 
		VALUES (?, ?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(ctx, query,
		log.TaskID,
		log.ProviderID,
		log.CompletionDate,
		log.Cost,
		log.LogNotes,
	)
	if err != nil {
		return fmt.Errorf("failed to create maintenance log: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	log.LogID = id
	return nil
}

func (r *maintenanceLogRepository) GetByID(ctx context.Context, id int64) (*models.MaintenanceLog, error) {
	query := `
		SELECT log_id, task_id, provider_id, completion_date, cost, log_notes 
		FROM Maintenance_Logs 
		WHERE log_id = ?
	`
	log := &models.MaintenanceLog{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&log.LogID,
		&log.TaskID,
		&log.ProviderID,
		&log.CompletionDate,
		&log.Cost,
		&log.LogNotes,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("maintenance log not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance log: %w", err)
	}

	return log, nil
}

func (r *maintenanceLogRepository) GetByTaskID(ctx context.Context, taskID int64) ([]*models.MaintenanceLog, error) {
	query := `
		SELECT log_id, task_id, provider_id, completion_date, cost, log_notes 
		FROM Maintenance_Logs 
		WHERE task_id = ?
		ORDER BY completion_date DESC
	`
	rows, err := r.db.QueryContext(ctx, query, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance logs by task: %w", err)
	}
	defer rows.Close()

	var logs []*models.MaintenanceLog
	for rows.Next() {
		log := &models.MaintenanceLog{}
		err := rows.Scan(
			&log.LogID,
			&log.TaskID,
			&log.ProviderID,
			&log.CompletionDate,
			&log.Cost,
			&log.LogNotes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan maintenance log: %w", err)
		}
		logs = append(logs, log)
	}

	return logs, nil
}

func (r *maintenanceLogRepository) GetAll(ctx context.Context) ([]*models.MaintenanceLog, error) {
	query := `
		SELECT log_id, task_id, provider_id, completion_date, cost, log_notes 
		FROM Maintenance_Logs
		ORDER BY completion_date DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all maintenance logs: %w", err)
	}
	defer rows.Close()

	var logs []*models.MaintenanceLog
	for rows.Next() {
		log := &models.MaintenanceLog{}
		err := rows.Scan(
			&log.LogID,
			&log.TaskID,
			&log.ProviderID,
			&log.CompletionDate,
			&log.Cost,
			&log.LogNotes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan maintenance log: %w", err)
		}
		logs = append(logs, log)
	}

	return logs, nil
}

func (r *maintenanceLogRepository) Update(ctx context.Context, log *models.MaintenanceLog) error {
	query := `
		UPDATE Maintenance_Logs 
		SET provider_id = ?, completion_date = ?, cost = ?, log_notes = ?
		WHERE log_id = ?
	`
	result, err := r.db.ExecContext(ctx, query,
		log.ProviderID,
		log.CompletionDate,
		log.Cost,
		log.LogNotes,
		log.LogID,
	)
	if err != nil {
		return fmt.Errorf("failed to update maintenance log: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("maintenance log not found")
	}

	return nil
}

func (r *maintenanceLogRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM Maintenance_Logs WHERE log_id = ?`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete maintenance log: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("maintenance log not found")
	}

	return nil
}
