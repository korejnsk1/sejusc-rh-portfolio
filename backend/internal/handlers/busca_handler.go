package handlers

import (
	"net/http"
	"strings"

	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

type BuscaHandler struct {
	repo *repository.BuscaRepository
}

func NewBuscaHandler(repo *repository.BuscaRepository) *BuscaHandler {
	return &BuscaHandler{repo: repo}
}

// Buscar expõe GET /api/busca?q=...&limit=... — busca unificada de
// funcionários e estagiários por nome, matrícula ou cargo, pra alimentar
// o CommandPalette.jsx do frontend. Leitura livre (qualquer papel
// autenticado), como o resto da API.
func (h *BuscaHandler) Buscar(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		response.Error(w, http.StatusBadRequest, "parâmetro 'q' é obrigatório")
		return
	}

	limit := parseIntDefault(r.URL.Query().Get("limit"), 10)
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	items, err := h.repo.Buscar(r.Context(), q, limit)
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar")
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"items": items})
}
