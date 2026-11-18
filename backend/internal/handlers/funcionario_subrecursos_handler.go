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

// FuncionarioSubrecursosHandler expõe os recursos aninhados de um
// funcionário (beneficiários, férias, transferências de lotação). Usa
// FuncionarioRepository só para validar que o funcionário existe antes de
// criar um filho — sem isso, um funcionario_id inexistente estouraria
// como erro de FK constraint (500) em vez de um 404 claro.
type FuncionarioSubrecursosHandler struct {
	funcionarios   *repository.FuncionarioRepository
	beneficiarios  *repository.BeneficiarioRepository
	ferias         *repository.FeriasRepository
	transferencias *repository.TransferenciaRepository
	setores        *repository.SetorRepository
	audit          *audit.Logger
}

func NewFuncionarioSubrecursosHandler(
	funcionarios *repository.FuncionarioRepository,
	beneficiarios *repository.BeneficiarioRepository,
	ferias *repository.FeriasRepository,
	transferencias *repository.TransferenciaRepository,
	setores *repository.SetorRepository,
	auditLogger *audit.Logger,
) *FuncionarioSubrecursosHandler {
	return &FuncionarioSubrecursosHandler{
		funcionarios:   funcionarios,
		beneficiarios:  beneficiarios,
		ferias:         ferias,
		transferencias: transferencias,
		setores:        setores,
		audit:          auditLogger,
	}
}

func (h *FuncionarioSubrecursosHandler) funcionarioExists(w http.ResponseWriter, r *http.Request, funcionarioID int64) bool {
	if _, err := h.funcionarios.FindByID(r.Context(), funcionarioID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "funcionário não encontrado")
			return false
		}
		response.ServerError(w, r, err, "erro ao verificar funcionário")
		return false
	}
	return true
}

// ---- beneficiários ----------------------------------------------------

func (h *FuncionarioSubrecursosHandler) ListBeneficiarios(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	out, err := h.beneficiarios.ListByFuncionario(r.Context(), funcionarioID)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar beneficiários")
		return
	}
	response.JSON(w, http.StatusOK, out)
}

func (h *FuncionarioSubrecursosHandler) CreateBeneficiario(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	if !h.funcionarioExists(w, r, funcionarioID) {
		return
	}

	var b models.Beneficiario
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if b.Nome == "" {
		response.Error(w, http.StatusBadRequest, "nome é obrigatório")
		return
	}
	if msg := validate.Data(b.DataNascimento, "data de nascimento"); msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	b.FuncionarioID = funcionarioID

	id, err := h.beneficiarios.Create(r.Context(), &b)
	if err != nil {
		response.ServerError(w, r, err, "erro ao criar beneficiário")
		return
	}
	b.ID = id
	h.audit.Log(r, "criar", "beneficiario", &id, fmt.Sprintf("dependente %s do funcionário #%d", b.Nome, funcionarioID), b)
	response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (h *FuncionarioSubrecursosHandler) DeleteBeneficiario(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	childID, err := parseInt64Param(r, "beneficiarioID")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id do beneficiário inválido")
		return
	}
	if err := h.beneficiarios.Delete(r.Context(), funcionarioID, childID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "beneficiário não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao excluir beneficiário")
		return
	}
	h.audit.Log(r, "excluir", "beneficiario", &childID, fmt.Sprintf("dependente removido do funcionário #%d", funcionarioID), nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "excluído"})
}

// ---- férias -------------------------------------------------------------

func (h *FuncionarioSubrecursosHandler) ListFerias(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	out, err := h.ferias.ListByFuncionario(r.Context(), funcionarioID)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar férias")
		return
	}
	response.JSON(w, http.StatusOK, out)
}

func (h *FuncionarioSubrecursosHandler) CreateFerias(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	if !h.funcionarioExists(w, r, funcionarioID) {
		return
	}

	var f models.FuncionarioFerias
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if f.DataInicio == nil || f.DataInicio.IsZero() || f.DataFim == nil || f.DataFim.IsZero() {
		response.Error(w, http.StatusBadRequest, "data de início e data de fim são obrigatórias")
		return
	}
	if msg := validate.PeriodoData(f.DataInicio, f.DataFim, "data de início", "data de fim"); msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	if f.Tipo == "" {
		f.Tipo = "ferias"
	}
	if !models.TipoFeriasValido(f.Tipo) {
		response.Error(w, http.StatusBadRequest, `tipo inválido: use "ferias", "licenca_maternidade", "licenca_paternidade", "licenca_medica" ou "licenca_especial"`)
		return
	}
	f.FuncionarioID = funcionarioID

	id, err := h.ferias.Create(r.Context(), &f)
	if err != nil {
		response.ServerError(w, r, err, "erro ao registrar férias")
		return
	}
	f.ID = id
	h.audit.Log(r, "criar", "ferias", &id, fmt.Sprintf("férias registradas para o funcionário #%d", funcionarioID), f)
	response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (h *FuncionarioSubrecursosHandler) DeleteFerias(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	childID, err := parseInt64Param(r, "feriasID")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id do registro de férias inválido")
		return
	}
	if err := h.ferias.Delete(r.Context(), funcionarioID, childID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "registro de férias não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao excluir registro de férias")
		return
	}
	h.audit.Log(r, "excluir", "ferias", &childID, fmt.Sprintf("registro de férias removido do funcionário #%d", funcionarioID), nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "excluído"})
}

// ---- transferências -----------------------------------------------------

func (h *FuncionarioSubrecursosHandler) ListTransferencias(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	out, err := h.transferencias.ListByFuncionario(r.Context(), funcionarioID)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar transferências")
		return
	}
	response.JSON(w, http.StatusOK, out)
}

// CreateTransferencia registra uma mudança de lotação E move o
// funcionário pro novo setor de fato — o corpo manda só o destino
// (para_setor_id); o setor de origem é resolvido automaticamente a
// partir do setor ATUAL do funcionário (o cliente não pode "mentir"
// sobre de onde estava vindo). Ver
// TransferenciaRepository.CriarERealocar.
func (h *FuncionarioSubrecursosHandler) CreateTransferencia(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	if !h.funcionarioExists(w, r, funcionarioID) {
		return
	}

	var t models.FuncionarioTransferencia
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if t.ParaSetorID == nil {
		response.Error(w, http.StatusBadRequest, "para_setor_id é obrigatório")
		return
	}
	novoSetor, ok := resolverSetorAtivo(r.Context(), w, r, h.setores, t.ParaSetorID)
	if !ok {
		return
	}
	t.FuncionarioID = funcionarioID

	id, err := h.transferencias.CriarERealocar(r.Context(), &t, novoSetor.ID, novoSetor.Nome)
	if err != nil {
		response.ServerError(w, r, err, "erro ao registrar transferência")
		return
	}
	t.ID = id
	h.audit.Log(r, "criar", "transferencia", &id, fmt.Sprintf("transferência registrada para o funcionário #%d", funcionarioID), t)
	response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (h *FuncionarioSubrecursosHandler) DeleteTransferencia(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	childID, err := parseInt64Param(r, "transferenciaID")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id da transferência inválido")
		return
	}
	if err := h.transferencias.Delete(r.Context(), funcionarioID, childID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "transferência não encontrada")
			return
		}
		response.ServerError(w, r, err, "erro ao excluir transferência")
		return
	}
	h.audit.Log(r, "excluir", "transferencia", &childID, fmt.Sprintf("transferência removida do funcionário #%d", funcionarioID), nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "excluído"})
}

func parseInt64Param(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, name), 10, 64)
}
