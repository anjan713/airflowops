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

type EnvironmentHandler struct {
	svc *services.EnvironmentService
}

func NewEnvironmentHandler(svc *services.EnvironmentService) *EnvironmentHandler {
	return &EnvironmentHandler{svc: svc}
}

func (h *EnvironmentHandler) Routes(r chi.Router) {
	r.Get("/environments", h.list)
	r.Post("/environments", h.create)
	r.Get("/environments/{id}", h.get)
	r.Post("/environments/{id}/sync-health", h.syncHealth)
	r.Delete("/environments/{id}", h.delete)
}

func (h *EnvironmentHandler) list(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	envs, err := h.svc.List(r.Context())
	if err != nil {
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, map[string]any{"environments": envs})
}

func (h *EnvironmentHandler) create(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var in services.CreateEnvironmentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.BadRequest(w, "invalid json body")
		return
	}
	env, err := h.svc.Create(r.Context(), in)
	if err != nil {
		if errors.Is(err, services.ErrInvalidInput) {
			httpx.BadRequest(w, err.Error())
			return
		}
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusCreated, env)
}

func (h *EnvironmentHandler) get(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.BadRequest(w, "invalid id")
		return
	}
	env, err := h.svc.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			httpx.NotFound(w, "environment not found")
			return
		}
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, env)
}

func (h *EnvironmentHandler) syncHealth(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.BadRequest(w, "invalid id")
		return
	}
	env, err := h.svc.SyncHealth(r.Context(), id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			httpx.NotFound(w, "environment not found")
			return
		}
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, env)
}

func (h *EnvironmentHandler) delete(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.BadRequest(w, "invalid id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			httpx.NotFound(w, "environment not found")
			return
		}
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, map[string]string{"status": "deleted"})
}
