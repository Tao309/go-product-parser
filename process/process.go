package process

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	operationName = "process_parsed_products"

	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"

	tableName = "process_runs"

	queryIsPending = `
	SELECT EXISTS(
        SELECT 1
        FROM ` + tableName + `
        WHERE operation = ? AND (status = ? OR status = ?)
    )
	`
	queryStartProcessing = `
	INSERT INTO	` + tableName + ` (operation, status, updated_at)
	VALUES (?,?,?)
	`
	queryComplete = `
	UPDATE	` + tableName + `
	SET status = :status, updated_at = :now
	WHERE operation = :operation
	`

	queryFailed = `
	UPDATE	` + tableName + `
	SET status = :status_failed, updated_at = :now, comment = :comment
	WHERE operation = :operation AND status = :status_processing
	`
)

type Service struct {
	ctx context.Context
	db  *sqlx.DB
}

func NewService(ctx context.Context, db *sqlx.DB) *Service {
	return &Service{
		ctx: ctx,
		db:  db,
	}
}

func (s *Service) IsPendingOrProcessing() (bool, error) {
	var exists bool

	err := s.db.GetContext(s.ctx, &exists, queryIsPending, operationName, StatusPending, StatusProcessing)
	if err != nil {
		return false, err
	}

	return exists, nil
}

func (s *Service) StartProcessing() error {
	result, err := s.db.ExecContext(s.ctx, queryStartProcessing, operationName, StatusProcessing, time.Now())

	if err != nil {
		return err
	}

	_, err = result.LastInsertId()
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) Complete() error {
	result, err := s.db.NamedExecContext(
		s.ctx,
		queryComplete,
		map[string]any{
			"status":    StatusCompleted,
			"operation": operationName,
			"now":       time.Now(),
		},
	)

	if err != nil {
		return err
	}

	_, err = result.RowsAffected()
	if err != nil {
		return err
	}

	return nil
}

func (s *Service) Fail(comment string) error {
	result, err := s.db.NamedExecContext(
		s.ctx,
		queryFailed,
		map[string]any{
			"status_failed":     StatusFailed,
			"status_processing": StatusProcessing,
			"operation":         operationName,
			"now":               time.Now(),
			"comment":           comment,
		},
	)

	if err != nil {
		return err
	}

	_, err = result.RowsAffected()
	if err != nil {
		return err
	}

	return nil
}
