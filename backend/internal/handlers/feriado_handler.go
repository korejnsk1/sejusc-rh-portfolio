package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

type FeriadoHandler struct {
	repo  *repository.FeriadoRepository
	audit *audit.Logger
}

func NewFeriadoHandler(repo *repository.FeriadoRepository, auditLogger *audit.Logger) *FeriadoHandler {
	return &FeriadoHandler{repo: repo, audit: auditLogger}
}

// List retorna todos os feriados, ou só de um ano com ?ano=2026 — usado
// tanto pela tela de calendário quanto internamente pelo cálculo de dias
// úteis da folha de frequência.
func (h *FeriadoHandler) List(w http.ResponseWriter, r *http.Request) {
	if raw := r.URL.Query().Get("ano"); raw != "" {
		ano, err := strconv.Atoi(raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "ano inválido")
			return
		}
		feriados, err := h.repo.ListByAno(r.Context(), ano)
		if err != nil {
			response.ServerError(w, r, err, "erro ao listar feriados")
			return
		}
		response.JSON(w, http.StatusOK, feriados)
		return
	}

	feriados, err := h.repo.List(r.Context())
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar feriados")
		return
	}
	response.JSON(w, http.StatusOK, feriados)
}

func (h *FeriadoHandler) Create(w http.ResponseWriter, r *http.Request) {
	var f models.Feriado
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if f.Estado == "" || f.Data == nil {
		response.Error(w, http.StatusBadRequest, "estado e data são obrigatórios")
		return
	}
	if f.Descricao == "" {
		f.Descricao = "Feriado Municipal"
	}

	id, err := h.repo.Create(r.Context(), &f)
	if errors.Is(err, repository.ErrDuplicate) {
		response.Error(w, http.StatusConflict, "já existe um feriado cadastrado para esse estado nessa data")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao criar feriado")
		return
	}
	h.audit.Log(r, "criar", "feriado", &id, f.Descricao, f)
	response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (h *FeriadoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "feriado não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao excluir feriado")
		return
	}
	h.audit.Log(r, "excluir", "feriado", &id, "feriado removido", nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "excluído"})
}
