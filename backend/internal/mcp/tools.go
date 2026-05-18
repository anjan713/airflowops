package mcp

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/anjan713/airflowops/backend/internal/models"
	"github.com/anjan713/airflowops/backend/internal/repositories"
	"github.com/anjan713/airflowops/backend/internal/services"
)

type Deps struct {
	EnvSvc *services.EnvironmentService
	DAGSvc *services.DAGService
	RunSvc *services.RunService
	LogSvc *services.LogService
}

func RegisterAll(s *Server, d Deps) {
	s.Register(Tool{
		Name:        "list_airflow_environments",
		Description: "List all managed Airflow environments.",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
		Handler: func(ctx context.Context, _ map[string]any) (any, error) {
			envs, err := d.EnvSvc.List(ctx)
			if err != nil {
				return nil, err
			}
			return map[string]any{"environments": envs}, nil
		},
	})

	s.Register(Tool{
		Name:        "get_environment_health",
		Description: "Get scheduler, worker, and webserver health for an Airflow environment by name.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"environment_name": map[string]any{"type": "string"},
			},
			"required": []string{"environment_name"},
		},
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			name, err := StringArg(args, "environment_name")
			if err != nil {
				return nil, err
			}
			env, err := d.EnvSvc.GetByName(ctx, name)
			if err != nil {
				return nil, err
			}
			synced, err := d.EnvSvc.SyncHealth(ctx, env.ID)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"environment_name":    synced.Name,
				"status":              synced.Status,
				"scheduler_status":    synced.SchedulerStatus,
				"worker_status":       synced.WorkerStatus,
				"webserver_status":    synced.WebserverStatus,
				"worker_pods_running": synced.WorkerPodsRunning,
			}, nil
		},
	})

	s.Register(Tool{
		Name:        "list_failed_dag_runs",
		Description: "List the most recent failed DAG runs for an Airflow environment by name.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"environment_name": map[string]any{"type": "string"},
				"limit":            map[string]any{"type": "integer"},
			},
			"required": []string{"environment_name"},
		},
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			name, err := StringArg(args, "environment_name")
			if err != nil {
				return nil, err
			}
			env, err := d.EnvSvc.GetByName(ctx, name)
			if err != nil {
				return nil, err
			}
			limit := IntArg(args, "limit", 10)
			runs, err := d.RunSvc.ListFailedByEnvironment(ctx, env.ID, limit)
			if err != nil {
				return nil, err
			}
			return map[string]any{"failed_runs": runs}, nil
		},
	})

	s.Register(Tool{
		Name:        "fetch_airflow_logs",
		Description: "Fetch logs filtered by environment name, source, and level.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"environment_name": map[string]any{"type": "string"},
				"source":           map[string]any{"type": "string"},
				"level":            map[string]any{"type": "string"},
				"limit":            map[string]any{"type": "integer"},
			},
			"required": []string{"environment_name"},
		},
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			name, err := StringArg(args, "environment_name")
			if err != nil {
				return nil, err
			}
			env, err := d.EnvSvc.GetByName(ctx, name)
			if err != nil {
				return nil, err
			}
			source, _ := args["source"].(string)
			level, _ := args["level"].(string)
			limit := IntArg(args, "limit", 100)

			logs, err := d.LogSvc.List(ctx, repositories.LogFilter{
				EnvironmentID: &env.ID,
				Source:        source,
				Level:         level,
				Limit:         limit,
			})
			if err != nil {
				return nil, err
			}
			return map[string]any{"logs": logs}, nil
		},
	})

	s.Register(Tool{
		Name:        "validate_dag",
		Description: "Validate a DAG file at a local file path (read-only).",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"file_path": map[string]any{"type": "string"},
			},
			"required": []string{"file_path"},
		},
		Handler: func(_ context.Context, args map[string]any) (any, error) {
			path, err := StringArg(args, "file_path")
			if err != nil {
				return nil, err
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return nil, fmt.Errorf("read file: %w", err)
			}
			v := d.DAGSvc.Validate(content, path)
			return map[string]any{
				"status":  v.Status,
				"message": v.Message,
				"dag_id":  v.DAGID,
			}, nil
		},
	})

	s.Register(Tool{
		Name:        "trigger_dag_run",
		Description: "Trigger a DAG run in an Airflow environment by environment_name + dag_id.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"environment_name": map[string]any{"type": "string"},
				"dag_id":           map[string]any{"type": "string"},
				"conf":             map[string]any{"type": "object"},
			},
			"required": []string{"environment_name", "dag_id"},
		},
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			envName, err := StringArg(args, "environment_name")
			if err != nil {
				return nil, err
			}
			dagID, err := StringArg(args, "dag_id")
			if err != nil {
				return nil, err
			}
			env, err := d.EnvSvc.GetByName(ctx, envName)
			if err != nil {
				return nil, err
			}
			dags, err := d.DAGSvc.List(ctx, &env.ID, "")
			if err != nil {
				return nil, err
			}
			var found *models.DAG
			for i := range dags {
				if dags[i].DAGID == dagID {
					found = &dags[i]
					break
				}
			}
			if found == nil {
				return nil, fmt.Errorf("dag %q not found in environment %q", dagID, envName)
			}
			run, err := d.RunSvc.Trigger(ctx, found.ID, MapArg(args, "conf"))
			if err != nil {
				return nil, err
			}
			return run, nil
		},
	})

	s.Register(Tool{
		Name:        "explain_latest_failure",
		Description: "Return the latest failed DAG run for a given environment + dag_id, with logs.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"environment_name": map[string]any{"type": "string"},
				"dag_id":           map[string]any{"type": "string"},
			},
			"required": []string{"environment_name", "dag_id"},
		},
		Handler: func(ctx context.Context, args map[string]any) (any, error) {
			envName, err := StringArg(args, "environment_name")
			if err != nil {
				return nil, err
			}
			dagID, err := StringArg(args, "dag_id")
			if err != nil {
				return nil, err
			}
			env, err := d.EnvSvc.GetByName(ctx, envName)
			if err != nil {
				return nil, err
			}
			runs, err := d.RunSvc.ListFailedByEnvironment(ctx, env.ID, 50)
			if err != nil {
				return nil, err
			}
			dags, err := d.DAGSvc.List(ctx, &env.ID, "")
			if err != nil {
				return nil, err
			}
			dagByID := map[string]string{}
			for _, dg := range dags {
				dagByID[dg.ID.String()] = dg.DAGID
			}
			for _, r := range runs {
				if dagByID[r.DAGID.String()] != dagID {
					continue
				}
				logs, _ := d.LogSvc.List(ctx, repositories.LogFilter{
					DAGRunID: &r.ID,
					Limit:    50,
				})
				return map[string]any{
					"run":         r,
					"recent_logs": logs,
					"summary":     fmt.Sprintf("Latest failed run %s for dag %s in %s", r.AirflowRunID, dagID, envName),
				}, nil
			}
			return nil, errors.New("no failed runs found for that dag in that environment")
		},
	})
}
