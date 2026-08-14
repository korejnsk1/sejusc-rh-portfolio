package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/internal/validate"
	"sejuscrh-v4/backend/pkg/response"
)

type EstagiarioHandler struct {
	repo    *repository.EstagiarioRepository
	setores *repository.SetorRepository
	audit   *audit.Logger
}

func NewEstagiarioHandler(repo *repository.EstagiarioRepository, setores *repository.SetorRepository, audit *audit.Logger) *EstagiarioHandler {
	return &EstagiarioHandler{repo: repo, setores: setores, audit: audit}
}

// resumoEstagiario espelha resumoFuncionario — só dados não sensíveis.
func resumoEstagiario(e *models.Estagiario) string {
	curso := "sem curso"
	if e.Curso != nil && *e.Curso != "" {
		curso = *e.Curso
	}
	return fmt.Sprintf("%s (%s)", e.Nome, curso)
}

type listEstagiariosResponse struct {
	Items []*models.Estagiario `json:"items"`
	Total int64                `json:"total"`
}

// List segue o mesmo contrato de FuncionarioHandler.List: ?nome=, ?curso=,
// ?setor_id=, ?status=, ?incluir_desligados=, ?limit=, ?offset=.
func (h *EstagiarioHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit := parseIntDefault(q.Get("limit"), 50)
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := parseIntDefault(q.Get("offset"), 0)
	if offset < 0 {
		offset = 0
	}
	incluirDesligados, _ := strconv.ParseBool(q.Get("incluir_desligados"))

	setorID, err := parseSetorIDParam(q.Get("setor_id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "setor_id inválido")
		return
	}

	filter := repository.EstagiarioFilter{
		Nome:              q.Get("nome"),
		Curso:             q.Get("curso"),
		SetorID:           setorID,
		Status:            q.Get("status"),
		IncluirDesligados: incluirDesligados,
		Limit:             limit,
		Offset:            offset,
	}

	items, total, err := h.repo.List(r.Context(), filter)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar estagiários")
		return
	}
	response.JSON(w, http.StatusOK, listEstagiariosResponse{Items: items, Total: total})
}

func (h *EstagiarioHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	estagiario, err := h.repo.FindByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "estagiário não encontrado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar estagiário")
		return
	}
	response.JSON(w, http.StatusOK, estagiario)
}

func (h *EstagiarioHandler) Create(w http.ResponseWriter, r *http.Request) {
	var e models.Estagiario
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if msg, ok := validateEstagiario(&e); !ok {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	if _, ok := resolverSetorAtivo(r.Context(), w, r, h.setores, e.SetorID); !ok {
		return
	}
	if e.Status == "" {
		e.Status = "ativo"
	}

	id, err := h.repo.Create(r.Context(), &e)
	if errors.Is(err, repository.ErrDuplicate) {
		response.Error(w, http.StatusConflict, "já existe um estagiário com esse CPF")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao criar estagiário")
		return
	}
	h.audit.Log(r, "criar", "estagiario", &id, resumoEstagiario(&e), nil)
	response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (h *EstagiarioHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	var e models.Estagiario
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if msg, ok := validateEstagiario(&e); !ok {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	// Ver o comentário equivalente em FuncionarioHandler.Update: Update é
	// substituição completa, então status vazio (zero value do Go) não
	// pode passar batido e apagar o status atual do registro.
	if e.Status == "" {
		response.Error(w, http.StatusBadRequest, "status é obrigatório na atualização")
		return
	}
	if _, ok := resolverSetorAtivo(r.Context(), w, r, h.setores, e.SetorID); !ok {
		return
	}

	err = h.repo.Update(r.Context(), id, &e)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Error(w, http.StatusNotFound, "estagiário não encontrado")
	case errors.Is(err, repository.ErrDuplicate):
		response.Error(w, http.StatusConflict, "já existe outro estagiário com esse CPF")
	case err != nil:
		response.ServerError(w, r, err, "erro ao atualizar estagiário")
	default:
		h.audit.Log(r, "atualizar", "estagiario", &id, resumoEstagiario(&e), nil)
		response.JSON(w, http.StatusOK, map[string]string{"status": "atualizado"})
	}
}

func (h *EstagiarioHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.repo.SoftDelete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "estagiário não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao desligar estagiário")
		return
	}
	h.audit.Log(r, "excluir", "estagiario", &id, "estagiário desligado", nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "desligado"})
}

func (h *EstagiarioHandler) Restore(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.repo.Restore(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "estagiário desligado não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao restaurar estagiário")
		return
	}
	h.audit.Log(r, "restaurar", "estagiario", &id, "estagiário restaurado", nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "restaurado"})
}

func validateEstagiario(e *models.Estagiario) (string, bool) {
	if e.Nome == "" {
		return "nome é obrigatório", false
	}
	if e.CPF != "" && !validate.CPF(e.CPF) {
		return "CPF inválido", false
	}
	return "", true
}
