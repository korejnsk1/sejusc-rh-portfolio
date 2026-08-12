package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

type AuthHandler struct {
	usuarios      *repository.UsuarioRepository
	jwtSecret     []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

func NewAuthHandler(usuarios *repository.UsuarioRepository, jwtSecret []byte, accessTTL, refreshTTL time.Duration) *AuthHandler {
	return &AuthHandler{usuarios: usuarios, jwtSecret: jwtSecret, accessTTL: accessTTL, refreshTTL: refreshTTL}
}

type loginRequest struct {
	Matricula string `json:"matricula"`
	Senha     string `json:"senha"`
}

type loginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// Login autentica por matrícula + senha. A senha é comparada com
// bcrypt.CompareHashAndPassword contra o hash armazenado — nunca há
// comparação de texto claro nem log da senha recebida.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if req.Matricula == "" || req.Senha == "" {
		response.Error(w, http.StatusBadRequest, "matricula e senha são obrigatórios")
		return
	}

	usuario, err := h.usuarios.FindByMatricula(r.Context(), req.Matricula)
	if errors.Is(err, repository.ErrNotFound) {
		// Mensagem genérica de propósito: não revelar se a matrícula existe.
		response.Error(w, http.StatusUnauthorized, "credenciais inválidas")
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "erro ao autenticar")
		return
	}

	if !usuario.Ativo {
		response.Error(w, http.StatusForbidden, "usuário inativo")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(usuario.PasswordHash), []byte(req.Senha)); err != nil {
		response.Error(w, http.StatusUnauthorized, "credenciais inválidas")
		return
	}

	now := time.Now()
	accessClaims := appmiddleware.Claims{
		UserID: usuario.ID,
		Role:   string(usuario.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(h.accessTTL)),
			Subject:   usuario.Matricula,
		},
	}
	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(h.jwtSecret)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "erro ao gerar token")
		return
	}

	refreshClaims := jwt.RegisteredClaims{
		Subject:   usuario.Matricula,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(h.refreshTTL)),
	}
	refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(h.jwtSecret)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "erro ao gerar refresh token")
		return
	}

	response.JSON(w, http.StatusOK, loginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(h.accessTTL.Seconds()),
	})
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
	if err != nil {
		response.Error(w, http.StatusNotFound, "usuário não encontrado")
		return
	}
	response.JSON(w, http.StatusOK, usuario)
}
