package server

import (
	"net/http"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

func TestRateLimitHTTP_BloqueiaAposEstourarARajada(t *testing.T) {
	app := newTestAppComRateLimit(t, 60, 2) // rajada de só 2 pra este teste
	_, token := app.criarUsuario(t, "Qualquer", "MAT-RL", "cpf-rl", "SenhaForte@123", models.RoleSecretaria)

	status1, _ := app.doJSON(t, http.MethodGet, "/api/dashboard/metricas", token, nil)
	status2, _ := app.doJSON(t, http.MethodGet, "/api/dashboard/metricas", token, nil)
	if status1 != http.StatusOK || status2 != http.StatusOK {
		t.Fatalf("as 2 primeiras requisições (dentro da rajada) deveriam passar: %d, %d", status1, status2)
	}

	status3, data := app.doJSON(t, http.MethodGet, "/api/dashboard/metricas", token, nil)
	if status3 != http.StatusTooManyRequests {
		t.Errorf("3ª requisição além da rajada: status = %d, want 429: %+v", status3, data)
	}
}

func TestLoginLockoutHTTP_BloqueiaContaAposTentativasSeguidas(t *testing.T) {
	app := newTestApp(t) // rate limit geral bem alto — este teste isola o bloqueio POR CONTA
	app.criarUsuario(t, "Alvo Do Ataque", "MAT-LOCKOUT", "cpf-lockout", "SenhaCorreta@123", models.RoleSecretaria)

	// 4 tentativas com senha errada não devem bloquear ainda (limite é 5).
	for i := 0; i < 4; i++ {
		status, _ := app.doJSON(t, http.MethodPost, "/api/auth/login", "", map[string]string{
			"cpf": "cpf-lockout", "senha": "senha-errada",
		})
		if status != http.StatusUnauthorized {
			t.Fatalf("tentativa %d: status = %d, want 401 (ainda não deveria estar bloqueado)", i+1, status)
		}
	}

	// 5ª falha: agora bloqueia.
	status, _ := app.doJSON(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"cpf": "cpf-lockout", "senha": "senha-errada",
	})
	if status != http.StatusUnauthorized {
		t.Fatalf("5ª tentativa: status = %d, want 401", status)
	}

	// Mesmo com a senha CORRETA agora, a conta deve seguir bloqueada.
	status, data := app.doJSON(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"cpf": "cpf-lockout", "senha": "SenhaCorreta@123",
	})
	if status != http.StatusTooManyRequests {
		t.Errorf("login com senha CORRETA durante bloqueio: status = %d, want 429: %+v", status, data)
	}
}

func TestLoginLockoutHTTP_NaoBloqueiaOutraContaNemLoginCorreto(t *testing.T) {
	app := newTestApp(t)
	app.criarUsuario(t, "Alvo", "MAT-LOCKOUT-2", "cpf-lockout-2", "SenhaCorreta@123", models.RoleSecretaria)
	app.criarUsuario(t, "Outro Usuario", "MAT-OUTRO", "cpf-outro-conta", "OutraSenha@123", models.RoleSecretaria)

	for i := 0; i < 5; i++ {
		app.doJSON(t, http.MethodPost, "/api/auth/login", "", map[string]string{
			"cpf": "cpf-lockout-2", "senha": "senha-errada",
		})
	}
	// A outra conta não deveria ser afetada.
	status, data := app.doJSON(t, http.MethodPost, "/api/auth/login", "", map[string]string{
		"cpf": "cpf-outro-conta", "senha": "OutraSenha@123",
	})
	if status != http.StatusOK {
		t.Errorf("login de conta não relacionada: status = %d, want 200: %+v", status, data)
	}
}
