package handlers

import (
	"encoding/json"
	"errors"
	stdhttp "net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	httpx "github.com/anjan713/airflowops/backend/internal/http"
	"github.com/anjan713/airflowops/backend/internal/repositories"
	"github.com/anjan713/airflowops/backend/internal/services"
)

type RunHandler struct {
	svc *services.RunService
}

func NewRunHandler(svc *services.RunService) *RunHandler {
	return &RunHandler{svc: svc}
}

func (h *RunHandler) Routes(r chi.Router) {
	r.Get("/runs", h.list)
	r.Get("/runs/{id}", h.get)
	r.Post("/dags/{id}/runs", h.trigger)
}

func (h *RunHandler) list(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	f := repositories.RunFilter{}
	if q := r.URL.Query().Get("environment_id"); q != "" {
		id, err := uuid.Parse(q)
		if err != nil {
			httpx.BadRequest(w, "invalid environment_id")
			return
		}
		f.EnvironmentID = &id
	}
	if q := r.URL.Query().Get("dag_id"); q != "" {
		id, err := uuid.Parse(q)
		if err != nil {
			httpx.BadRequest(w, "invalid dag_id")
			return
		}
		f.DAGID = &id
	}
	f.Status = r.URL.Query().Get("status")

	runs, err := h.svc.List(r.Context(), f)
	if err != nil {
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, map[string]any{"runs": runs})
}

func (h *RunHandler) get(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.BadRequest(w, "invalid id")
		return
	}
	run, err := h.svc.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			httpx.NotFound(w, "run not found")
			return
		}
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, run)
}

type triggerRequest struct {
	Conf map[string]any `json:"conf"`
}

func (h *RunHandler) trigger(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	dagID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.BadRequest(w, "invalid dag id")
		return
	}
	var body triggerRequest
	if r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			httpx.BadRequest(w, "invalid json body")
			return
		}
	}
	run, err := h.svc.Trigger(r.Context(), dagID, body.Conf)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrNotFound):
			httpx.NotFound(w, "dag not found")
		case errors.Is(err, services.ErrInvalidInput):
			httpx.BadRequest(w, err.Error())
		default:
			httpx.Internal(w, err.Error())
		}
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusCreated, run)
}
