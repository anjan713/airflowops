package handlers

import (
	"encoding/json"
	stdhttp "net/http"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anjan713/airflowops/backend/internal/http"
	"github.com/anjan713/airflowops/backend/internal/repositories"
)

type SettingsHandler struct {
	repo *repositories.SettingsRepo
}

func NewSettingsHandler(repo *repositories.SettingsRepo) *SettingsHandler {
	return &SettingsHandler{repo: repo}
}

func (h *SettingsHandler) Routes(r chi.Router) {
	r.Get("/settings", h.get)
	r.Put("/settings", h.put)
}

var defaultSettings = map[string]string{
	"default_namespace_prefix": "airflow",
	"default_airflow_version":  "2.9.3",
	"helm_chart_version":       "1.15.0",
	"log_retention_days":       "7",
	"mcp_enabled":              "true",
}

func (h *SettingsHandler) get(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	out, err := h.repo.GetAll(r.Context())
	if err != nil {
		httpx.Internal(w, err.Error())
		return
	}
	merged := map[string]string{}
	for k, v := range defaultSettings {
		merged[k] = v
	}
	for k, v := range out {
		merged[k] = v
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, merged)
}

func (h *SettingsHandler) put(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	var in map[string]string
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.BadRequest(w, "invalid json body")
		return
	}
	if len(in) == 0 {
		httpx.BadRequest(w, "no settings provided")
		return
	}
	if err := h.repo.Upsert(r.Context(), in); err != nil {
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, map[string]string{"status": "ok"})
}
