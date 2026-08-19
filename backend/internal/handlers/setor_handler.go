package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

type SetorHandler struct {
	repo  *repository.SetorRepository
	audit *audit.Logger
}

func NewSetorHandler(repo *repository.SetorRepository, auditLogger *audit.Logger) *SetorHandler {
	return &SetorHandler{repo: repo, audit: auditLogger}
}

// List retorna todos os setores — ?ativo=true/false filtra, sem o
// parâmetro devolve todos (mesmo padrão de UsuarioHandler.List).
func (h *SetorHandler) List(w http.ResponseWriter, r *http.Request) {
	var ativoFilter *bool
	if raw := r.URL.Query().Get("ativo"); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "ativo inválido: use true ou false")
			return
		}
		ativoFilter = &v
	}

	setores, err := h.repo.List(r.Context(), ativoFilter)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar setores")
		return
	}
	response.JSON(w, http.StatusOK, setores)
}

type criarSetorRequest struct {
	Nome       string `json:"nome"`
	SetorPaiID *int64 `json:"setor_pai_id,omitempty"`
}

func (h *SetorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req criarSetorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if req.Nome == "" {
		response.Error(w, http.StatusBadRequest, "nome é obrigatório")
		return
	}
	if _, ok := resolverSetorAtivo(r.Context(), w, r, h.repo, req.SetorPaiID); !ok {
		return
	}

	id, err := h.repo.Create(r.Context(), req.Nome, req.SetorPaiID)
	if errors.Is(err, repository.ErrDuplicate) {
		response.Error(w, http.StatusConflict, "já existe um setor com esse nome")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao criar setor")
		return
	}
	h.audit.Log(r, "criar", "setor", &id, req.Nome, nil)
	response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

type atualizarSetorRequest struct {
	Nome       string `json:"nome"`
	Ativo      bool   `json:"ativo"`
	SetorPaiID *int64 `json:"setor_pai_id,omitempty"`
}

// Update substitui nome/ativo por completo (mesmo padrão de
// UsuarioHandler.Update) — não existe rota de DELETE: "desativar"
// (ativo=false) é como um setor deixa de aparecer pra novas
// atribuições sem quebrar o histórico de quem já está nele.
func (h *SetorHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	var req atualizarSetorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if req.Nome == "" {
		response.Error(w, http.StatusBadRequest, "nome é obrigatório")
		return
	}
	if req.SetorPaiID != nil && *req.SetorPaiID == id {
		response.Error(w, http.StatusBadRequest, "um setor não pode ser pai de si mesmo")
		return
	}
	if _, ok := resolverSetorAtivo(r.Context(), w, r, h.repo, req.SetorPaiID); !ok {
		return
	}

	err = h.repo.Update(r.Context(), id, req.Nome, req.Ativo, req.SetorPaiID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Error(w, http.StatusNotFound, "setor não encontrado")
	case errors.Is(err, repository.ErrDuplicate):
		response.Error(w, http.StatusConflict, "já existe outro setor com esse nome")
	case err != nil:
		response.ServerError(w, r, err, "erro ao atualizar setor")
	default:
		h.audit.Log(r, "atualizar", "setor", &id, req.Nome, req)
		response.JSON(w, http.StatusOK, map[string]string{"status": "atualizado"})
	}
}

// resolverSetorAtivo confere que setorID existe e está ativo antes de
// deixar um funcionário/estagiário/transferência apontar pra ele — sem
// isso, um setor_id inexistente estouraria como erro de FK constraint
// (500) em vez de um 404/400 claro, e um setor DESATIVADO não deveria
// receber NOVAS atribuições (quem já apontava pra ele antes de ser
// desativado continua válido, só não pode ganhar mais gente).
//
// Escreve a resposta de erro ela mesma e devolve nil quando algo deu
// errado — mesmo padrão de funcionarioExists em
// funcionario_subrecursos_handler.go. Quando setorID é nil, não há nada
// pra validar (campo opcional) e devolve (nil, true).
func resolverSetorAtivo(ctx context.Context, w http.ResponseWriter, r *http.Request, setores *repository.SetorRepository, setorID *int64) (*models.Setor, bool) {
	if setorID == nil {
		return nil, true
	}
	setor, err := setores.FindByID(ctx, *setorID)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "setor não encontrado")
		return nil, false
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao verificar setor")
		return nil, false
	}
	if !setor.Ativo {
		response.Error(w, http.StatusBadRequest, "setor está inativo — reative-o antes de atribuir novos funcionários/estagiários")
		return nil, false
	}
	return setor, true
}
