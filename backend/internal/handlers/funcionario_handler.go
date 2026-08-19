package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/internal/validate"
	"sejuscrh-v4/backend/pkg/response"
)

type FuncionarioHandler struct {
	repo    *repository.FuncionarioRepository
	setores *repository.SetorRepository
	audit   *audit.Logger
}

func NewFuncionarioHandler(repo *repository.FuncionarioRepository, setores *repository.SetorRepository, audit *audit.Logger) *FuncionarioHandler {
	return &FuncionarioHandler{repo: repo, setores: setores, audit: audit}
}

// resumoFuncionario monta uma mensagem de auditoria só com dados NÃO
// sensíveis (nome, cargo, lotação) — nunca CPF/RG/salário/endereço/etc.
// Ver o comentário no topo de internal/audit/audit.go.
func resumoFuncionario(f *models.Funcionario) string {
	cargo := "sem cargo"
	if f.Cargo != nil && *f.Cargo != "" {
		cargo = *f.Cargo
	}
	return fmt.Sprintf("%s (%s)", f.Nome, cargo)
}

// List retorna uma página de funcionários, com filtros e contagem total
// para o frontend montar paginação de verdade:
//
//	?nome=, ?cargo=, ?setor_id=, ?status=, ?vinculo=  — filtros
//	?incluir_desligados=true                          — inclui soft-deleted
//	?limit= (padrão 50, máx 200), ?offset= (padrão 0)
func (h *FuncionarioHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit, offset := paginationParams(q, 50, 200)
	incluirDesligados, _ := strconv.ParseBool(q.Get("incluir_desligados"))

	setorID, err := parseSetorIDParam(q.Get("setor_id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "setor_id inválido")
		return
	}

	filter := repository.FuncionarioFilter{
		Nome:              q.Get("nome"),
		Cargo:             q.Get("cargo"),
		SetorID:           setorID,
		Status:            q.Get("status"),
		Vinculo:           q.Get("vinculo"),
		IncluirDesligados: incluirDesligados,
		Limit:             limit,
		Offset:            offset,
	}

	items, total, err := h.repo.List(r.Context(), filter)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar funcionários")
		return
	}
	response.Paginated(w, http.StatusOK, items, total)
}

func (h *FuncionarioHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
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
		response.ServerError(w, r, err, "erro ao buscar funcionário")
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
	if msg, ok := validateFuncionario(&f); !ok {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	// Só no Create, de propósito — ver o comentário em validate.Data sobre
	// o funcionário legado com data_nascimento=1111-01-01: essa checagem
	// impede que dado novo assim ENTRE no sistema, mas não trava a edição
	// de quem já está com uma data ruim salva.
	if msg := validate.Data(f.DataNascimento, "data de nascimento"); msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	if _, ok := resolverSetorAtivo(r.Context(), w, r, h.setores, f.SetorID); !ok {
		return
	}
	if f.Status == "" {
		f.Status = "ativo"
	}

	id, err := h.repo.Create(r.Context(), &f)
	if errors.Is(err, repository.ErrDuplicate) {
		response.Error(w, http.StatusConflict, "já existe um funcionário com esse CPF")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao criar funcionário")
		return
	}
	h.audit.Log(r, "criar", "funcionario", &id, resumoFuncionario(&f), nil)
	response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// Update sobrescreve o funcionário inteiro — o frontend deve carregar o
// registro atual (GET), editar em memória e mandar o objeto completo de
// volta, não um patch parcial.
func (h *FuncionarioHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	var f models.Funcionario
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if msg, ok := validateFuncionario(&f); !ok {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	// Update é "substituição completa": ao contrário de Create, não há
	// status padrão — exigir explicitamente evita que status="" (zero
	// value do Go quando o campo não vem no JSON) vire uma string vazia
	// gravada contra a coluna ENUM do banco, o que o MySQL rejeita em modo
	// estrito e antes vazava como 500 genérico em vez de um 400 claro.
	if !validFuncionarioStatus(f.Status) {
		response.Error(w, http.StatusBadRequest, "status inválido: use ativo, ferias, afastado ou desligado")
		return
	}
	if _, ok := resolverSetorAtivo(r.Context(), w, r, h.setores, f.SetorID); !ok {
		return
	}

	err = h.repo.Update(r.Context(), id, &f)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		response.Error(w, http.StatusNotFound, "funcionário não encontrado")
	case errors.Is(err, repository.ErrDuplicate):
		response.Error(w, http.StatusConflict, "já existe outro funcionário com esse CPF")
	case err != nil:
		response.ServerError(w, r, err, "erro ao atualizar funcionário")
	default:
		h.audit.Log(r, "atualizar", "funcionario", &id, resumoFuncionario(&f), nil)
		response.JSON(w, http.StatusOK, map[string]string{"status": "atualizado"})
	}
}

// Delete desliga um funcionário (soft delete — ver repository.SoftDelete).
// Nunca apaga o registro de verdade.
func (h *FuncionarioHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.repo.SoftDelete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "funcionário não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao desligar funcionário")
		return
	}
	h.audit.Log(r, "excluir", "funcionario", &id, "funcionário desligado", nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "desligado"})
}

// Restore reverte um desligamento feito por engano.
func (h *FuncionarioHandler) Restore(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	if err := h.repo.Restore(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "funcionário desligado não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao restaurar funcionário")
		return
	}
	h.audit.Log(r, "restaurar", "funcionario", &id, "funcionário restaurado", nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "restaurado"})
}

// validateFuncionario checa os campos obrigatórios comuns a Create/Update.
// Retorna (mensagem, false) no primeiro problema encontrado.
func validateFuncionario(f *models.Funcionario) (string, bool) {
	if f.Nome == "" {
		return "nome é obrigatório", false
	}
	if f.CPF != "" && !validate.CPF(f.CPF) {
		return "CPF inválido", false
	}
	if f.GrauInstrucao != nil && *f.GrauInstrucao != "" && !validFuncionarioGrauInstrucao(*f.GrauInstrucao) {
		return "grau de instrução inválido", false
	}
	return "", true
}

// validFuncionarioGrauInstrucao espelha o ENUM da coluna `grau_instrucao`
// em funcionarios (migrations/000007_ficha_funcional) — mantenha em
// sincronia com a migration. Campo opcional (nil é sempre válido); só
// entra aqui quando um valor foi informado.
func validFuncionarioGrauInstrucao(v string) bool {
	switch v {
	case "fundamental_incompleto", "fundamental_completo",
		"medio_incompleto", "medio_completo",
		"superior_incompleto", "superior_completo",
		"pos_graduacao", "mestrado", "doutorado":
		return true
	default:
		return false
	}
}

// validFuncionarioStatus espelha o ENUM da coluna `status` em
// funcionarios — mantenha em sincronia com a migration.
func validFuncionarioStatus(status string) bool {
	switch status {
	case "ativo", "ferias", "afastado", "desligado":
		return true
	default:
		return false
	}
}

func parseIDParam(r *http.Request) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
}

// parseSetorIDParam converte o valor de ?setor_id= num *int64 — string
// vazia (parâmetro ausente) vira nil (sem filtro), qualquer coisa que
// não seja um inteiro é erro (o caller devolve 400, não ignora
// silenciosamente um filtro que a pessoa claramente tentou usar).
func parseSetorIDParam(raw string) (*int64, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return nil, err
	}
	return &id, nil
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
