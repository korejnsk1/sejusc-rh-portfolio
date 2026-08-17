package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"sejuscrh-v4/backend/internal/audit"
	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

type ConfiguracaoHandler struct {
	repo  *repository.ConfiguracaoRepository
	audit *audit.Logger
}

func NewConfiguracaoHandler(repo *repository.ConfiguracaoRepository, auditLogger *audit.Logger) *ConfiguracaoHandler {
	return &ConfiguracaoHandler{repo: repo, audit: auditLogger}
}

// Get devolve a configuração global — leitura livre (qualquer papel
// autenticado, ver router.go): o Dashboard de todo mundo precisa ler
// painel_bi_url pra montar o iframe.
func (h *ConfiguracaoHandler) Get(w http.ResponseWriter, r *http.Request) {
	config, err := h.repo.Get(r.Context())
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusInternalServerError, "configuração do sistema não encontrada — verifique as migrations")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar configuração")
		return
	}
	response.JSON(w, http.StatusOK, config)
}

type updateConfiguracaoRequest struct {
	PainelBIURL string `json:"painel_bi_url"`
}

// UpdatePainelBI troca a URL do painel Power BI embutido no Dashboard —
// só admin (ver router.go). Valida esquema http(s) explicitamente porque o
// valor vai direto pro atributo `src` de um <iframe> no frontend: sem essa
// checagem, qualquer string (inclusive `javascript:`) seria aceita e
// serializada como veio.
func (h *ConfiguracaoHandler) UpdatePainelBI(w http.ResponseWriter, r *http.Request) {
	var req updateConfiguracaoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}

	parsed, err := url.Parse(req.PainelBIURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		response.Error(w, http.StatusBadRequest, "URL inválida — informe um endereço http(s) completo")
		return
	}

	claims, ok := appmiddleware.FromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "não autenticado")
		return
	}

	if err := h.repo.UpdatePainelBIURL(r.Context(), req.PainelBIURL, claims.UserID); err != nil {
		response.ServerError(w, r, err, "erro ao atualizar configuração")
		return
	}
	h.audit.Log(r, "atualizar", "configuracao", nil, "URL do painel Power BI atualizada", nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "atualizado"})
}
