package handlers

import (
	"net/http"

	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

type DashboardHandler struct {
	repo *repository.DashboardRepository
}

func NewDashboardHandler(repo *repository.DashboardRepository) *DashboardHandler {
	return &DashboardHandler{repo: repo}
}

// Metricas expõe GET /api/dashboard/metricas — leitura livre para
// qualquer papel autenticado (mesmo padrão de /funcionarios GET), já que
// nenhum dos números agregados aqui é sensível. Ver models.DashboardMetricas
// para o que está incluído e o que ficou de fora por enquanto.
func (h *DashboardHandler) Metricas(w http.ResponseWriter, r *http.Request) {
	m, err := h.repo.Metricas(r.Context())
	if err != nil {
		response.ServerError(w, r, err, "erro ao calcular métricas do dashboard")
		return
	}
	response.JSON(w, http.StatusOK, m)
}
