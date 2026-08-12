package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

type FuncionarioHandler struct {
	repo *repository.FuncionarioRepository
}

func NewFuncionarioHandler(repo *repository.FuncionarioRepository) *FuncionarioHandler {
	return &FuncionarioHandler{repo: repo}
}

// List retorna uma página de funcionários. ?limit e ?offset são opcionais
// (padrão: 50 / 0).
func (h *FuncionarioHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := parseIntDefault(r.URL.Query().Get("limit"), 50)
	offset := parseIntDefault(r.URL.Query().Get("offset"), 0)
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	funcionarios, err := h.repo.List(r.Context(), limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "erro ao listar funcionários")
		return
	}
	response.JSON(w, http.StatusOK, funcionarios)
}

func (h *FuncionarioHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	funcionario, err := h.repo.FindByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "funcionário não encontrado")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "erro ao buscar funcionário")
		return
	}
	response.JSON(w, http.StatusOK, funcionario)
}

func (h *FuncionarioHandler) Create(w http.ResponseWriter, r *http.Request) {
	var f models.Funcionario
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if f.Nome == "" {
		response.Error(w, http.StatusBadRequest, "nome é obrigatório")
		return
	}
	if f.Status == "" {
		f.Status = "ativo"
	}

	id, err := h.repo.Create(r.Context(), &f)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "erro ao criar funcionário")
		return
	}
	response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func parseIntDefault(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}
