package handlers

import (
	"net/http"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/pkg/response"
)

// HealthHandler expõe /api/health, usado pelo HEALTHCHECK do container e
// por monitoramento externo.
type HealthHandler struct {
	db *sqlx.DB
}

func NewHealthHandler(db *sqlx.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	if err := h.db.PingContext(r.Context()); err != nil {
		response.Error(w, http.StatusServiceUnavailable, "banco de dados indisponível")
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
