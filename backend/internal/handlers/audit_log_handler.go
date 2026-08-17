package handlers

import (
	"net/http"
	"strconv"
	"time"

	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

// AuditLogHandler expõe a trilha de auditoria — só admin (ver
// internal/server/router.go). É uma feature administrativa/de segurança
// (quem fez o quê, de onde), por isso mais restrita que os outros GETs do
// sistema (que qualquer papel autenticado lê).
type AuditLogHandler struct {
	repo *repository.AuditLogRepository
}

func NewAuditLogHandler(repo *repository.AuditLogRepository) *AuditLogHandler {
	return &AuditLogHandler{repo: repo}
}

// List retorna a trilha de auditoria, mais recente primeiro. Filtros
// opcionais: ?usuario_id=, ?entidade=, ?entidade_id=, ?acao=,
// ?de=AAAA-MM-DD, ?ate=AAAA-MM-DD, ?limit= (padrão 50, máx 200), ?offset=.
func (h *AuditLogHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit, offset := paginationParams(q, 50, 200)

	filter := repository.AuditLogFilter{
		Entidade: q.Get("entidade"),
		Acao:     q.Get("acao"),
		Limit:    limit,
		Offset:   offset,
	}

	if raw := q.Get("usuario_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "usuario_id inválido")
			return
		}
		filter.UsuarioID = &id
	}
	if raw := q.Get("entidade_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "entidade_id inválido")
			return
		}
		filter.EntidadeID = &id
	}
	if raw := q.Get("de"); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "de inválido (use AAAA-MM-DD)")
			return
		}
		filter.De = &t
	}
	if raw := q.Get("ate"); raw != "" {
		t, err := time.Parse("2006-01-02", raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "ate inválido (use AAAA-MM-DD)")
			return
		}
		// Fim do dia, senão "ate=hoje" excluiria os registros de hoje
		// (comparação seria contra 00:00:00 do dia informado).
		t = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		filter.Ate = &t
	}

	items, total, err := h.repo.List(r.Context(), filter)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar auditoria")
		return
	}
	response.Paginated(w, http.StatusOK, items, total)
}
