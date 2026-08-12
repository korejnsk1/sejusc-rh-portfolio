package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"sejuscrh-v4/backend/pkg/response"
)

type contextKey string

const claimsContextKey contextKey = "claims"

// Tipos de token aceitos no claim "typ". Access e refresh token são ambos
// JWTs assinados com o mesmo segredo — sem esse campo, um refresh token
// (validade de dias) seria aceito por engano em qualquer rota protegida
// como se fosse um access token (validade de minutos), e vice-versa no
// endpoint de refresh. Auth() e o handler de refresh cada um só aceita o
// seu tipo.
const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// Claims são os dados embutidos nos tokens (access e refresh). UserID e
// Role só são preenchidos em access tokens — o refresh token carrega
// apenas Subject (matrícula) e Typ, de propósito: o papel é revalidado do
// banco a cada refresh, então uma mudança de papel/desativação de conta
// feita pelo admin passa a valer no próximo refresh, não só no próximo
// login.
type Claims struct {
	UserID int64  `json:"uid,omitempty"`
	Role   string `json:"role,omitempty"`
	Typ    string `json:"typ"`
	jwt.RegisteredClaims
}

// Auth valida o header `Authorization: Bearer <token>` em toda rota
// protegida e injeta os Claims no contexto da requisição. Só aceita
// access tokens (typ=access) — um refresh token nunca autentica uma
// requisição de API diretamente.
func Auth(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := ParseToken(secret, bearerToken(r))
			if err != nil || claims.Typ != TokenTypeAccess {
				response.Error(w, http.StatusUnauthorized, "token inválido ou expirado")
				return
			}

			ctx := context.WithValue(r.Context(), claimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ParseToken valida a assinatura e a expiração de um JWT (access ou
// refresh) e retorna seus Claims. Usado por Auth (access) e pelo handler
// de refresh (refresh) — cada chamador checa o campo Typ que precisa.
func ParseToken(secret []byte, raw string) (*Claims, error) {
	if raw == "" {
		return nil, jwt.ErrTokenMalformed
	}
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return secret, nil
	})
	if err != nil || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(header, "Bearer ")
}

// RequireRole restringe uma rota a papéis específicos. Deve vir depois de
// Auth na cadeia de middlewares.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := FromContext(r.Context())
			if !ok || !allowed[claims.Role] {
				response.Error(w, http.StatusForbidden, "acesso não permitido para este papel")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// FromContext extrai os Claims injetados por Auth.
func FromContext(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*Claims)
	return claims, ok
}
