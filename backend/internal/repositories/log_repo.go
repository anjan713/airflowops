package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anjan713/airflowops/backend/internal/models"
)

type LogRepo struct {
	pool *pgxpool.Pool
}

func NewLogRepo(pool *pgxpool.Pool) *LogRepo {
	return &LogRepo{pool: pool}
}

func (r *LogRepo) Insert(ctx context.Context, e *models.LogEntry) error {
	meta := e.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}
	const q = `
		INSERT INTO logs (id, environment_id, dag_id, dag_run_id, source, level, message, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,$9)
	`
	_, err = r.pool.Exec(ctx, q,
		e.ID, e.EnvironmentID, e.DAGID, e.DAGRunID,
		e.Source, e.Level, e.Message, string(metaJSON), e.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert log: %w", err)
	}
	return nil
}

type LogFilter struct {
	EnvironmentID *uuid.UUID
	DAGID         *uuid.UUID
	DAGRunID      *uuid.UUID
	Source        string
	Level         string
	Limit         int
}

func (r *LogRepo) List(ctx context.Context, f LogFilter) ([]models.LogEntry, error) {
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
	if f.DAGRunID != nil {
		args = append(args, *f.DAGRunID)
		conds = append(conds, fmt.Sprintf("dag_run_id = $%d", len(args)))
	}
	if f.Source != "" {
		args = append(args, f.Source)
		conds = append(conds, fmt.Sprintf("source = $%d", len(args)))
	}
	if f.Level != "" {
		args = append(args, f.Level)
		conds = append(conds, fmt.Sprintf("level = $%d", len(args)))
	}
	limit := f.Limit
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	args = append(args, limit)

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	q := fmt.Sprintf(`
		SELECT id, environment_id, dag_id, dag_run_id, source, level, message, metadata, created_at
		FROM logs %s ORDER BY created_at DESC LIMIT $%d
	`, where, len(args))

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("query logs: %w", err)
	}
	defer rows.Close()

	out := make([]models.LogEntry, 0)
	for rows.Next() {
		var (
			e       models.LogEntry
			metaRaw []byte
		)
		if err := rows.Scan(
			&e.ID, &e.EnvironmentID, &e.DAGID, &e.DAGRunID,
			&e.Source, &e.Level, &e.Message, &metaRaw, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan log: %w", err)
		}
		if len(metaRaw) > 0 {
			_ = json.Unmarshal(metaRaw, &e.Metadata)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
