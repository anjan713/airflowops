package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anjan713/airflowops/backend/internal/models"
)

type DAGRepo struct {
	pool *pgxpool.Pool
}

func NewDAGRepo(pool *pgxpool.Pool) *DAGRepo {
	return &DAGRepo{pool: pool}
}

func (r *DAGRepo) Create(ctx context.Context, d *models.DAG) error {
	const q = `
		INSERT INTO dags (
			id, environment_id, dag_id, file_name, file_path,
			validation_status, validation_message, deployed_status,
			created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	`
	_, err := r.pool.Exec(ctx, q,
		d.ID, d.EnvironmentID, d.DAGID, d.FileName, d.FilePath,
		d.ValidationStatus, nullString(d.ValidationMessage), d.DeployedStatus,
		d.CreatedAt, d.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert dag: %w", err)
	}
	return nil
}

func (r *DAGRepo) List(ctx context.Context, environmentID *uuid.UUID, status string) ([]models.DAG, error) {
	var (
		args  []any
		conds []string
	)
	if environmentID != nil {
		args = append(args, *environmentID)
		conds = append(conds, fmt.Sprintf("environment_id = $%d", len(args)))
	}
	if status != "" {
		args = append(args, status)
		conds = append(conds, fmt.Sprintf("deployed_status = $%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	q := fmt.Sprintf(`
		SELECT id, environment_id, dag_id, file_name, file_path,
		       validation_status, COALESCE(validation_message, ''), deployed_status,
		       created_at, updated_at
		FROM dags %s ORDER BY created_at DESC
	`, where)

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query dags: %w", err)
	}
	defer rows.Close()

	out := make([]models.DAG, 0)
	for rows.Next() {
		var d models.DAG
		if err := rows.Scan(
			&d.ID, &d.EnvironmentID, &d.DAGID, &d.FileName, &d.FilePath,
			&d.ValidationStatus, &d.ValidationMessage, &d.DeployedStatus,
			&d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan dag: %w", err)
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *DAGRepo) Get(ctx context.Context, id uuid.UUID) (*models.DAG, error) {
	const q = `
		SELECT id, environment_id, dag_id, file_name, file_path,
		       validation_status, COALESCE(validation_message, ''), deployed_status,
		       created_at, updated_at
		FROM dags WHERE id = $1
	`
	var d models.DAG
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&d.ID, &d.EnvironmentID, &d.DAGID, &d.FileName, &d.FilePath,
		&d.ValidationStatus, &d.ValidationMessage, &d.DeployedStatus,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get dag: %w", err)
	}
	return &d, nil
}

func (r *DAGRepo) GetByDagID(ctx context.Context, environmentID uuid.UUID, dagID string) (*models.DAG, error) {
	const q = `
		SELECT id, environment_id, dag_id, file_name, file_path,
		       validation_status, COALESCE(validation_message, ''), deployed_status,
		       created_at, updated_at
		FROM dags WHERE environment_id = $1 AND dag_id = $2
	`
	var d models.DAG
	err := r.pool.QueryRow(ctx, q, environmentID, dagID).Scan(
		&d.ID, &d.EnvironmentID, &d.DAGID, &d.FileName, &d.FilePath,
		&d.ValidationStatus, &d.ValidationMessage, &d.DeployedStatus,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get dag by dag_id: %w", err)
	}
	return &d, nil
}

func (r *DAGRepo) UpdateValidation(ctx context.Context, id uuid.UUID, status, message string) error {
	const q = `
		UPDATE dags
		   SET validation_status = $2,
		       validation_message = $3,
		       updated_at = now()
		 WHERE id = $1
	`
	tag, err := r.pool.Exec(ctx, q, id, status, nullString(message))
	if err != nil {
		return fmt.Errorf("update validation: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *DAGRepo) UpdateDeployStatus(ctx context.Context, id uuid.UUID, status string) error {
	const q = `UPDATE dags SET deployed_status = $2, updated_at = now() WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id, status)
	if err != nil {
		return fmt.Errorf("update deploy status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *DAGRepo) RecordDeployment(ctx context.Context, dep *models.DAGDeployment) error {
	const q = `
		INSERT INTO dag_deployments (id, dag_id, environment_id, status, message, started_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.pool.Exec(ctx, q,
		dep.ID, dep.DAGID, dep.EnvironmentID, dep.Status, nullString(dep.Message),
		dep.StartedAt, dep.CompletedAt,
	)
	if err != nil {
		return fmt.Errorf("insert deployment: %w", err)
	}
	return nil
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
