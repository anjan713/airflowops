package repositories

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anjan713/airflowops/backend/internal/models"
)

var ErrNotFound = errors.New("not found")

type EnvironmentRepo struct {
	pool *pgxpool.Pool
}

func NewEnvironmentRepo(pool *pgxpool.Pool) *EnvironmentRepo {
	return &EnvironmentRepo{pool: pool}
}

func (r *EnvironmentRepo) Create(ctx context.Context, e *models.Environment) error {
	const q = `
		INSERT INTO airflow_environments (
			id, name, namespace, airflow_version, helm_release_name,
			status, scheduler_status, worker_status, webserver_status,
			worker_pods_running, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`
	_, err := r.pool.Exec(ctx, q,
		e.ID, e.Name, e.Namespace, e.AirflowVersion, e.HelmReleaseName,
		e.Status, e.SchedulerStatus, e.WorkerStatus, e.WebserverStatus,
		e.WorkerPodsRunning, e.CreatedAt, e.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert env: %w", err)
	}
	return nil
}

func (r *EnvironmentRepo) List(ctx context.Context) ([]models.Environment, error) {
	const q = `
		SELECT id, name, namespace, airflow_version, helm_release_name,
		       status, scheduler_status, worker_status, webserver_status,
		       worker_pods_running, created_at, updated_at
		FROM airflow_environments
		ORDER BY created_at DESC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("query envs: %w", err)
	}
	defer rows.Close()

	out := make([]models.Environment, 0)
	for rows.Next() {
		var e models.Environment
		if err := rows.Scan(
			&e.ID, &e.Name, &e.Namespace, &e.AirflowVersion, &e.HelmReleaseName,
			&e.Status, &e.SchedulerStatus, &e.WorkerStatus, &e.WebserverStatus,
			&e.WorkerPodsRunning, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan env: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *EnvironmentRepo) Get(ctx context.Context, id uuid.UUID) (*models.Environment, error) {
	const q = `
		SELECT id, name, namespace, airflow_version, helm_release_name,
		       status, scheduler_status, worker_status, webserver_status,
		       worker_pods_running, created_at, updated_at
		FROM airflow_environments
		WHERE id = $1
	`
	var e models.Environment
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&e.ID, &e.Name, &e.Namespace, &e.AirflowVersion, &e.HelmReleaseName,
		&e.Status, &e.SchedulerStatus, &e.WorkerStatus, &e.WebserverStatus,
		&e.WorkerPodsRunning, &e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get env: %w", err)
	}
	return &e, nil
}

func (r *EnvironmentRepo) GetByName(ctx context.Context, name string) (*models.Environment, error) {
	const q = `
		SELECT id, name, namespace, airflow_version, helm_release_name,
		       status, scheduler_status, worker_status, webserver_status,
		       worker_pods_running, created_at, updated_at
		FROM airflow_environments
		WHERE name = $1
	`
	var e models.Environment
	err := r.pool.QueryRow(ctx, q, name).Scan(
		&e.ID, &e.Name, &e.Namespace, &e.AirflowVersion, &e.HelmReleaseName,
		&e.Status, &e.SchedulerStatus, &e.WorkerStatus, &e.WebserverStatus,
		&e.WorkerPodsRunning, &e.CreatedAt, &e.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get env by name: %w", err)
	}
	return &e, nil
}

func (r *EnvironmentRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	const q = `UPDATE airflow_environments SET status = $2, updated_at = now() WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id, status)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *EnvironmentRepo) UpdateHealth(ctx context.Context, id uuid.UUID, scheduler, worker, webserver string, workerPods int) error {
	const q = `
		UPDATE airflow_environments
		   SET scheduler_status = $2,
		       worker_status = $3,
		       webserver_status = $4,
		       worker_pods_running = $5,
		       updated_at = now()
		 WHERE id = $1
	`
	tag, err := r.pool.Exec(ctx, q, id, scheduler, worker, webserver, workerPods)
	if err != nil {
		return fmt.Errorf("update health: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *EnvironmentRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM airflow_environments WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("delete env: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
