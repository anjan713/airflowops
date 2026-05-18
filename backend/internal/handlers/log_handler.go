package handlers

import (
	stdhttp "net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	httpx "github.com/anjan713/airflowops/backend/internal/http"
	"github.com/anjan713/airflowops/backend/internal/repositories"
	"github.com/anjan713/airflowops/backend/internal/services"
)

type LogHandler struct {
	svc *services.LogService
}

func NewLogHandler(svc *services.LogService) *LogHandler {
	return &LogHandler{svc: svc}
}

func (h *LogHandler) Routes(r chi.Router) {
	r.Get("/logs", h.list)
}

func (h *LogHandler) list(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	f := repositories.LogFilter{}
	q := r.URL.Query()

	if v := q.Get("environment_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			httpx.BadRequest(w, "invalid environment_id")
			return
		}
		f.EnvironmentID = &id
	}
	if v := q.Get("dag_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			httpx.BadRequest(w, "invalid dag_id")
			return
		}
		f.DAGID = &id
	}
	if v := q.Get("dag_run_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			httpx.BadRequest(w, "invalid dag_run_id")
			return
		}
		f.DAGRunID = &id
	}
	f.Source = q.Get("source")
	f.Level = q.Get("level")
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			httpx.BadRequest(w, "invalid limit")
			return
		}
		f.Limit = n
	}

	logs, err := h.svc.List(r.Context(), f)
	if err != nil {
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, map[string]any{"logs": logs})
}
