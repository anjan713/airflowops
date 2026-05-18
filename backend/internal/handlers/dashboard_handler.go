package handlers

import (
	stdhttp "net/http"

	"github.com/go-chi/chi/v5"

	httpx "github.com/anjan713/airflowops/backend/internal/http"
	"github.com/anjan713/airflowops/backend/internal/services"
)

type DashboardHandler struct {
	svc *services.DashboardService
}

func NewDashboardHandler(svc *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{svc: svc}
}

func (h *DashboardHandler) Routes(r chi.Router) {
	r.Get("/dashboard/summary", h.summary)
}

func (h *DashboardHandler) summary(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	s, err := h.svc.Summary(r.Context())
	if err != nil {
		httpx.Internal(w, err.Error())
		return
	}
	httpx.WriteJSON(w, stdhttp.StatusOK, s)
}
