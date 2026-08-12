package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/models"
	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/internal/validate"
	"sejuscrh-v4/backend/pkg/response"
)

type AuthHandler struct {
	usuarios   *repository.UsuarioRepository
	audit      *audit.Logger
	jwtSecret  []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewAuthHandler(usuarios *repository.UsuarioRepository, auditLogger *audit.Logger, jwtSecret []byte, accessTTL, refreshTTL time.Duration) *AuthHandler {
	return &AuthHandler{usuarios: usuarios, audit: auditLogger, jwtSecret: jwtSecret, accessTTL: accessTTL, refreshTTL: refreshTTL}
}

type tokenPairResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// issueTokenPair gera o par access+refresh para um usuário já autenticado
// (login) ou revalidado (refresh). Único lugar do sistema que assina
// tokens — Login e Refresh só chamam isso.
func (h *AuthHandler) issueTokenPair(usuario *models.Usuario) (tokenPairResponse, error) {
	now := time.Now()

	accessClaims := appmiddleware.Claims{
		UserID: usuario.ID,
		Role:   string(usuario.Role),
		Typ:    appmiddleware.TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(h.accessTTL)),
			Subject:   usuario.Matricula,
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(h.jwtSecret)
	if err != nil {
		return tokenPairResponse{}, err
	}

	// O refresh token carrega só Subject+Typ (sem role) — o papel é
	// revalidado do banco a cada uso em Refresh(), nunca confiado no token.
	refreshClaims := appmiddleware.Claims{
		Typ: appmiddleware.TokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   usuario.Matricula,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(h.refreshTTL)),
		},
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(h.jwtSecret)
	if err != nil {
		return tokenPairResponse{}, err
	}

	return tokenPairResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(h.accessTTL.Seconds()),
	}, nil
}

type loginRequest struct {
	CPF   string `json:"cpf"`
	Senha string `json:"senha"`
}

// Login autentica por CPF + senha — a tela de login
// (frontend/src/pages/Login.jsx) só coleta CPF, sem campo de matrícula.
// CPF é buscado pelo blind index (nunca por igualdade em texto claro, ver
// UsuarioRepository.FindByCPF); aceita com ou sem pontuação, já que
// crypto.BlindIndex normaliza antes de calcular o hash. A senha é
// comparada com bcrypt.CompareHashAndPassword contra o hash armazenado —
// nunca há comparação de texto claro nem log da senha recebida.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if req.CPF == "" || req.Senha == "" {
		response.Error(w, http.StatusBadRequest, "cpf e senha são obrigatórios")
		return
	}

	usuario, err := h.usuarios.FindByCPF(r.Context(), req.CPF)
	if errors.Is(err, repository.ErrNotFound) {
		// Mensagem genérica de propósito: não revelar se o CPF existe. O
		// log de auditoria fica sem usuario_id (não sabemos de quem era a
		// tentativa) — só serve pra detectar volume anormal de tentativas
		// por IP, ver ip_address em audit_logs.
		h.audit.LogUsuario(r, nil, "login_falhou", "sessao", nil, "CPF não encontrado")
		response.Error(w, http.StatusUnauthorized, "credenciais inválidas")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao autenticar")
		return
	}

	if !usuario.Ativo {
		h.audit.LogUsuario(r, &usuario.ID, "login_falhou", "sessao", &usuario.ID, "conta inativa")
		response.Error(w, http.StatusForbidden, "usuário inativo")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(usuario.PasswordHash), []byte(req.Senha)); err != nil {
		h.audit.LogUsuario(r, &usuario.ID, "login_falhou", "sessao", &usuario.ID, "senha incorreta")
		response.Error(w, http.StatusUnauthorized, "credenciais inválidas")
		return
	}

	tokens, err := h.issueTokenPair(usuario)
	if err != nil {
		response.ServerError(w, r, err, "erro ao gerar token")
		return
	}
	h.audit.LogUsuario(r, &usuario.ID, "login", "sessao", &usuario.ID, fmt.Sprintf("login de %s", usuario.Nome))
	response.JSON(w, http.StatusOK, tokens)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// Refresh troca um refresh token válido por um novo par access+refresh
// (rotação: o refresh usado não é reaproveitado). O papel e o status
// (ativo/inativo) são relidos do banco aqui — se o admin trocou o papel do
// usuário ou o desativou depois do login, isso passa a valer neste
// refresh, sem esperar o access token antigo expirar.
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}

	claims, err := appmiddleware.ParseToken(h.jwtSecret, req.RefreshToken)
	if err != nil || claims.Typ != appmiddleware.TokenTypeRefresh {
		response.Error(w, http.StatusUnauthorized, "refresh token inválido ou expirado")
		return
	}

	usuario, err := h.usuarios.FindByMatricula(r.Context(), claims.Subject)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusUnauthorized, "refresh token inválido ou expirado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao renovar sessão")
		return
	}
	if !usuario.Ativo {
		response.Error(w, http.StatusForbidden, "usuário inativo")
		return
	}

	tokens, err := h.issueTokenPair(usuario)
	if err != nil {
		response.ServerError(w, r, err, "erro ao gerar token")
		return
	}
	response.JSON(w, http.StatusOK, tokens)
}

type changePasswordRequest struct {
	SenhaAtual string `json:"senha_atual"`
	SenhaNova  string `json:"senha_nova"`
}

// ChangePassword troca a senha do próprio usuário autenticado — exige a
// senha atual mesmo no primeiro acesso (o admin comunica a senha inicial
// por fora do sistema; exigi-la aqui evita que alguém com o access token
// roubado, mas sem a senha, troque a senha e tranque o dono de fora).
// Zera `primeiro_acesso` ao final.
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	claims, ok := appmiddleware.FromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "não autenticado")
		return
	}

	var req changePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if msg := validate.Password(req.SenhaNova); msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}

	usuario, err := h.usuarios.FindByID(r.Context(), claims.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "usuário não encontrado")
		return
	}
	if err != nil {
		// Antes caía tudo em "usuário não encontrado" (404), inclusive uma
		// falha real de banco — 404 errado e sem log da causa.
		response.ServerError(w, r, err, "erro ao buscar usuário")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(usuario.PasswordHash), []byte(req.SenhaAtual)); err != nil {
		response.Error(w, http.StatusUnauthorized, "senha atual incorreta")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.SenhaNova), bcrypt.DefaultCost)
	if err != nil {
		response.ServerError(w, r, err, "erro ao processar nova senha")
		return
	}
	if err := h.usuarios.UpdatePassword(r.Context(), usuario.ID, string(hash), false); err != nil {
		response.ServerError(w, r, err, "erro ao salvar nova senha")
		return
	}

	h.audit.Log(r, "trocar_senha", "usuario", &usuario.ID, "senha trocada pelo próprio usuário", nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "senha atualizada"})
}

// Me retorna os dados do usuário autenticado (extraído do token pelo
// middleware Auth), útil para o frontend hidratar a sessão após reload.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := appmiddleware.FromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "não autenticado")
		return
	}
	usuario, err := h.usuarios.FindByID(r.Context(), claims.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "usuário não encontrado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar usuário")
		return
	}
	response.JSON(w, http.StatusOK, usuario)
}
