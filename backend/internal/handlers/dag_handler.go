package handlers

import (
	"errors"
	stdhttp "net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	httpx "github.com/anjan713/airflowops/backend/internal/http"
	"github.com/anjan713/airflowops/backend/internal/repositories"
	"github.com/anjan713/airflowops/backend/internal/services"
)

type DAGHandler struct {
	svc *services.DAGService
}

func NewDAGHandler(svc *services.DAGService) *DAGHandler {
	return &DAGHandler{svc: svc}
}

func (h *DAGHandler) Routes(r chi.Router) {
	r.Get("/dags", h.list)
	r.Get("/dags/{id}", h.get)
	r.Post("/dags/upload", h.upload)
	r.Post("/dags/{id}/validate", h.revalidate)
	r.Post("/dags/{id}/deploy", h.deploy)
}

func (h *DAGHandler) list(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var envID *uuid.UUID
	if q := r.URL.Query().Get("environment_id"); q != "" {
		id, err := uuid.Parse(q)
		if err != nil {
			httpx.BadRequest(w, "invalid environment_id")
			return
		}
		envID = &id
	}
	status := r.URL.Query().Get("status")
	dags, err := h.svc.List(r.Context(), envID, status)
	if err != nil {
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, map[string]any{"dags": dags})
}

func (h *DAGHandler) get(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.BadRequest(w, "invalid id")
		return
	}
	dag, err := h.svc.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			httpx.NotFound(w, "dag not found")
			return
		}
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, dag)
}

func (h *DAGHandler) upload(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		httpx.BadRequest(w, "invalid multipart form")
		return
	}
	envIDStr := r.FormValue("environment_id")
	envID, err := uuid.Parse(envIDStr)
	if err != nil {
		httpx.BadRequest(w, "invalid environment_id")
		return
	}
	file, fh, err := r.FormFile("file")
	if err != nil {
		httpx.BadRequest(w, "missing file")
		return
	}
	defer file.Close()

	res, err := h.svc.Upload(r.Context(), envID, fh.Filename, file)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrUnsupportedFileType):
			httpx.BadRequest(w, "only .py files are allowed")
		case errors.Is(err, services.ErrFileTooLarge):
			httpx.BadRequest(w, "file exceeds 1 MiB limit")
		case errors.Is(err, repositories.ErrNotFound):
			httpx.NotFound(w, "environment not found")
		default:
			httpx.Internal(w, err.Error())
		}
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusCreated, map[string]any{
		"dag_id":             res.DAG.ID,
		"validation_status":  res.DAG.ValidationStatus,
		"validation_message": res.ValidationMessage,
		"dag":                res.DAG,
	})
}

func (h *DAGHandler) revalidate(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.BadRequest(w, "invalid id")
		return
	}
	dag, err := h.svc.Revalidate(r.Context(), id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			httpx.NotFound(w, "dag not found")
			return
		}
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, dag)
}

func (h *DAGHandler) deploy(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.BadRequest(w, "invalid id")
		return
	}
	dag, err := h.svc.Deploy(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, repositories.ErrNotFound):
			httpx.NotFound(w, "dag not found")
		case errors.Is(err, services.ErrInvalidInput):
			httpx.BadRequest(w, err.Error())
		case errors.Is(err, services.ErrEnvironmentNotReady):
			httpx.BadRequest(w, "environment is not running")
		default:
			httpx.Internal(w, err.Error())
		}
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, dag)
}
