package mcp

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBAudit struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

func NewDBAudit(pool *pgxpool.Pool, logger *slog.Logger) *DBAudit {
	return &DBAudit{pool: pool, logger: logger}
}

func (a *DBAudit) Record(ctx context.Context, toolName string, input map[string]any, status, outputSummary string) {
	if a.pool == nil {
		return
	}
	if input == nil {
		input = map[string]any{}
	}
	inputJSON, err := json.Marshal(input)
	if err != nil {
		a.logger.Error("audit marshal input", "err", err)
		return
	}
	const q = `
		INSERT INTO mcp_audit_events (id, tool_name, input, output_summary, status, created_at)
		VALUES ($1, $2, $3::jsonb, $4, $5, $6)
	`
	if _, err := a.pool.Exec(ctx, q,
		uuid.New(), toolName, string(inputJSON), outputSummary, status, time.Now().UTC(),
	); err != nil {
		a.logger.Error("audit insert", "err", err, "tool", toolName)
	}
}
