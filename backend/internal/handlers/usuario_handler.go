package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"

	"sejuscrh-v4/backend/internal/audit"
	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/internal/validate"
	"sejuscrh-v4/backend/pkg/response"
)

// UsuarioHandler gerencia contas de acesso — todas as rotas aqui exigem
// role=admin (ver internal/server/router.go). É o único jeito de criar
// contas rh/secretaria: não existe autocadastro no sistema.
type UsuarioHandler struct {
	repo  *repository.UsuarioRepository
	audit *audit.Logger
}

func NewUsuarioHandler(repo *repository.UsuarioRepository, auditLogger *audit.Logger) *UsuarioHandler {
	return &UsuarioHandler{repo: repo, audit: auditLogger}
}

func isValidRole(role models.Role) bool {
	return role == models.RoleAdmin || role == models.RoleRH || role == models.RoleSecretaria
}

type createUsuarioRequest struct {
	Nome      string      `json:"nome"`
	Matricula string      `json:"matricula"`
	Senha     string      `json:"senha"`
	Role      models.Role `json:"role"`
	Cargo     *string     `json:"cargo,omitempty"`
	CPF       string      `json:"cpf,omitempty"`
}

// Create cadastra uma nova conta (rh, secretaria ou outro admin). A senha
// informada é a senha temporária inicial — primeiro_acesso fica true, e o
// usuário é obrigado a trocá-la no primeiro login (ver
// AuthHandler.ChangePassword). O admin comunica essa senha ao usuário por
// fora do sistema (não há e-mail configurado).
func (h *UsuarioHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createUsuarioRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if req.Nome == "" || req.Matricula == "" {
		response.Error(w, http.StatusBadRequest, "nome e matricula são obrigatórios")
		return
	}
	if msg := validate.Password(req.Senha); msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	if !isValidRole(req.Role) {
		response.Error(w, http.StatusBadRequest, "role inválida: use admin, rh ou secretaria")
		return
	}
	// CPF é obrigatório aqui — é a credencial de login (ver
	// AuthHandler.Login e frontend/src/pages/Login.jsx, que só pede CPF,
	// sem matrícula). Sem CPF a conta ficaria criada mas ninguém
	// conseguiria entrar nela.
	if req.CPF == "" {
		response.Error(w, http.StatusBadRequest, "cpf é obrigatório")
		return
	}
	if !validate.CPF(req.CPF) {
		response.Error(w, http.StatusBadRequest, "CPF inválido")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Senha), bcrypt.DefaultCost)
	if err != nil {
		response.ServerError(w, r, err, "erro ao processar senha")
		return
	}

	usuario := &models.Usuario{
		Nome:           req.Nome,
		Matricula:      req.Matricula,
		PasswordHash:   string(hash),
		Role:           req.Role,
		Cargo:          req.Cargo,
		CPF:            req.CPF,
		PrimeiroAcesso: true,
		Ativo:          true,
	}

	id, err := h.repo.Create(r.Context(), usuario)
	if errors.Is(err, repository.ErrDuplicate) {
		response.Error(w, http.StatusConflict, "já existe um usuário com essa matrícula ou CPF")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao criar usuário")
		return
	}
	h.audit.Log(r, "criar", "usuario", &id, fmt.Sprintf("conta %s criada (matrícula %s, papel %s)", req.Nome, req.Matricula, req.Role), nil)
	response.JSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// List retorna todos os usuários cadastrados. Filtros opcionais:
// ?role=admin|rh|secretaria e ?ativo=true|false.
func (h *UsuarioHandler) List(w http.ResponseWriter, r *http.Request) {
	var roleFilter *models.Role
	if raw := r.URL.Query().Get("role"); raw != "" {
		role := models.Role(raw)
		if !isValidRole(role) {
			response.Error(w, http.StatusBadRequest, "role inválida: use admin, rh ou secretaria")
			return
		}
		roleFilter = &role
	}

	var ativoFilter *bool
	if raw := r.URL.Query().Get("ativo"); raw != "" {
		ativo, err := strconv.ParseBool(raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "ativo deve ser true ou false")
			return
		}
		ativoFilter = &ativo
	}

	usuarios, err := h.repo.List(r.Context(), roleFilter, ativoFilter)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar usuários")
		return
	}
	response.JSON(w, http.StatusOK, usuarios)
}

type updateUsuarioRequest struct {
	Nome  string      `json:"nome"`
	Cargo *string     `json:"cargo,omitempty"`
	Role  models.Role `json:"role"`
	Ativo bool        `json:"ativo"`
}

// Update altera nome, cargo, papel e status ativo de uma conta —
// substituição completa desses campos (mesmo padrão de PUT usado em
// funcionários/estagiários: manda o objeto inteiro, não um patch
// parcial). Nunca troca CPF nem senha (ver ResetPassword). Duas travas
// de segurança, checadas nesta ordem:
//  1. o admin não pode alterar a própria conta por aqui (evita se
//     rebaixar/desativar sem querer e ficar trancado fora da gestão de
//     usuários);
//  2. o último admin ativo do sistema não pode ser rebaixado nem
//     desativado (senão ninguém mais consegue gerenciar contas).
func (h *UsuarioHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	// Falha fechado de propósito: se por algum motivo os claims não
	// estiverem no contexto (não deveria acontecer — esta rota já exige
	// Auth antes), nega em vez de pular a checagem de auto-alteração.
	claims, ok := appmiddleware.FromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "não autenticado")
		return
	}
	if claims.UserID == id {
		response.Error(w, http.StatusBadRequest, "use a tela de perfil para alterar a própria conta")
		return
	}

	var req updateUsuarioRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if req.Nome == "" {
		response.Error(w, http.StatusBadRequest, "nome é obrigatório")
		return
	}
	if !isValidRole(req.Role) {
		response.Error(w, http.StatusBadRequest, "role inválida: use admin, rh ou secretaria")
		return
	}

	alvo, err := h.repo.FindByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "usuário não encontrado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar usuário")
		return
	}

	perdeAdmin := alvo.Role == models.RoleAdmin && (req.Role != models.RoleAdmin || !req.Ativo)
	if perdeAdmin {
		admins, err := h.repo.CountActiveAdmins(r.Context())
		if err != nil {
			response.ServerError(w, r, err, "erro ao validar administradores")
			return
		}
		if admins <= 1 {
			response.Error(w, http.StatusConflict, "não é possível remover o último administrador ativo do sistema")
			return
		}
	}

	if err := h.repo.Update(r.Context(), id, req.Nome, req.Cargo, req.Role, req.Ativo); err != nil {
		response.ServerError(w, r, err, "erro ao atualizar usuário")
		return
	}
	h.audit.Log(r, "trocar_papel", "usuario", &id,
		fmt.Sprintf("%s: nome %q → %q, papel %s → %s, ativo %v → %v", alvo.Matricula, alvo.Nome, req.Nome, alvo.Role, req.Role, alvo.Ativo, req.Ativo), nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "atualizado"})
}

type resetPasswordRequest struct {
	SenhaTemporaria string `json:"senha_temporaria"`
}

// ResetPassword define uma nova senha temporária para outro usuário (ex.:
// esqueceu a senha) e força troca no próximo login (primeiro_acesso=true).
// Não exige a senha antiga — quem chama isso já é admin.
func (h *UsuarioHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	var req resetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if msg := validate.Password(req.SenhaTemporaria); msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.SenhaTemporaria), bcrypt.DefaultCost)
	if err != nil {
		response.ServerError(w, r, err, "erro ao processar senha")
		return
	}

	if err := h.repo.UpdatePassword(r.Context(), id, string(hash), true); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "usuário não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao resetar senha")
		return
	}
	// Nunca logar a senha temporária em si — só que um reset aconteceu.
	h.audit.Log(r, "resetar_senha", "usuario", &id, "senha temporária redefinida pelo admin", nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "senha redefinida"})
}
