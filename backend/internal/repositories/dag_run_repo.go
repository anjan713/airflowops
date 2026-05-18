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

type DAGRunRepo struct {
	pool *pgxpool.Pool
}

func NewDAGRunRepo(pool *pgxpool.Pool) *DAGRunRepo {
	return &DAGRunRepo{pool: pool}
}

func (r *DAGRunRepo) Create(ctx context.Context, run *models.DAGRun) error {
	const q = `
		INSERT INTO dag_runs (id, dag_id, environment_id, airflow_run_id, status, started_at, completed_at, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	`
	_, err := r.pool.Exec(ctx, q,
		run.ID, run.DAGID, run.EnvironmentID, run.AirflowRunID, run.Status,
		run.StartedAt, run.CompletedAt, run.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert run: %w", err)
	}
	return nil
}

type RunFilter struct {
	EnvironmentID *uuid.UUID
	DAGID         *uuid.UUID
	Status        string
}

func (r *DAGRunRepo) List(ctx context.Context, f RunFilter) ([]models.DAGRun, error) {
	var args []any
	var conds []string
	if f.EnvironmentID != nil {
		args = append(args, *f.EnvironmentID)
		conds = append(conds, fmt.Sprintf("environment_id = $%d", len(args)))
	}
	if f.DAGID != nil {
		args = append(args, *f.DAGID)
		conds = append(conds, fmt.Sprintf("dag_id = $%d", len(args)))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	q := fmt.Sprintf(`
		SELECT id, dag_id, environment_id, airflow_run_id, status, started_at, completed_at, created_at
		FROM dag_runs %s ORDER BY created_at DESC LIMIT 200
	`, where)

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query runs: %w", err)
	}
	defer rows.Close()

	out := make([]models.DAGRun, 0)
	for rows.Next() {
		var run models.DAGRun
		if err := rows.Scan(
			&run.ID, &run.DAGID, &run.EnvironmentID, &run.AirflowRunID, &run.Status,
			&run.StartedAt, &run.CompletedAt, &run.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan run: %w", err)
		}
		out = append(out, run)
	}
	return out, rows.Err()
}

func (r *DAGRunRepo) Get(ctx context.Context, id uuid.UUID) (*models.DAGRun, error) {
	const q = `
		SELECT id, dag_id, environment_id, airflow_run_id, status, started_at, completed_at, created_at
		FROM dag_runs WHERE id = $1
	`
	var run models.DAGRun
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&run.ID, &run.DAGID, &run.EnvironmentID, &run.AirflowRunID, &run.Status,
		&run.StartedAt, &run.CompletedAt, &run.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get run: %w", err)
	}
	return &run, nil
}

func (r *DAGRunRepo) ListFailedByEnvironment(ctx context.Context, envID uuid.UUID, limit int) ([]models.DAGRun, error) {
	if limit <= 0 {
		limit = 20
	}
	const q = `
		SELECT id, dag_id, environment_id, airflow_run_id, status, started_at, completed_at, created_at
		FROM dag_runs
		WHERE environment_id = $1 AND status = 'failed'
		ORDER BY created_at DESC LIMIT $2
	`
	rows, err := r.pool.Query(ctx, q, envID, limit)
	if err != nil {
		return nil, fmt.Errorf("query failed runs: %w", err)
	}
	defer rows.Close()

	out := make([]models.DAGRun, 0)
	for rows.Next() {
		var run models.DAGRun
		if err := rows.Scan(
			&run.ID, &run.DAGID, &run.EnvironmentID, &run.AirflowRunID, &run.Status,
			&run.StartedAt, &run.CompletedAt, &run.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan failed run: %w", err)
		}
		out = append(out, run)
	}
	return out, rows.Err()
}

func (r *DAGRunRepo) CountByStatus(ctx context.Context, status string) (int, error) {
	const q = `SELECT COUNT(*) FROM dag_runs WHERE status = $1`
	var n int
	if err := r.pool.QueryRow(ctx, q, status).Scan(&n); err != nil {
		return 0, fmt.Errorf("count runs: %w", err)
	}
	return n, nil
}
