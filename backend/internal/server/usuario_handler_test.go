package server

import (
	"net/http"
	"testing"

	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/models"
)

func TestUsuarioHTTP_UpdateNomeCargoPapelStatus(t *testing.T) {
	app := newTestApp(t)
	_, tokenAdmin := app.criarUsuario(t, "Admin", "MAT-ADMIN-UPD", "cpf-admin-upd", "SenhaForte@123", models.RoleAdmin)
	idAlvo, _ := app.criarUsuario(t, "Nome Original", "MAT-ALVO", "cpf-alvo-upd", "SenhaForte@123", models.RoleRH)

	status, data := app.doJSON(t, http.MethodPut, "/api/usuarios/"+itoa(float64(idAlvo)), tokenAdmin, map[string]any{
		"nome": "Nome Atualizado", "cargo": "Coordenador", "role": "rh", "ativo": true,
	})
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %+v", status, data)
	}

	status, data = app.doJSON(t, http.MethodGet, "/api/usuarios?role=rh", tokenAdmin, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %+v", status, data)
	}
	items := data["data"].([]any)
	found := false
	for _, item := range items {
		u := item.(map[string]any)
		if u["id"] == float64(idAlvo) {
			found = true
			if u["nome"] != "Nome Atualizado" {
				t.Errorf("nome = %v, want %q", u["nome"], "Nome Atualizado")
			}
			if u["cargo"] != "Coordenador" {
				t.Errorf("cargo = %v, want %q", u["cargo"], "Coordenador")
			}
		}
	}
	if !found {
		t.Fatal("usuário atualizado não apareceu na listagem")
	}
}

func TestUsuarioHTTP_Update_SemNomeDa400(t *testing.T) {
	app := newTestApp(t)
	_, tokenAdmin := app.criarUsuario(t, "Admin", "MAT-ADMIN-NN", "cpf-admin-nn", "SenhaForte@123", models.RoleAdmin)
	idAlvo, _ := app.criarUsuario(t, "Alvo", "MAT-ALVO-NN", "cpf-alvo-nn", "SenhaForte@123", models.RoleRH)

	status, _ := app.doJSON(t, http.MethodPut, "/api/usuarios/"+itoa(float64(idAlvo)), tokenAdmin, map[string]any{
		"cargo": "X", "role": "rh", "ativo": true,
	})
	if status != http.StatusBadRequest {
		t.Errorf("status sem nome = %d, want 400", status)
	}
}

func TestAceitarTermoHTTP(t *testing.T) {
	app := newTestApp(t)
	_, token := app.criarUsuario(t, "Alguem", "MAT-TERMO", "cpf-termo", "SenhaForte@123", models.RoleSecretaria)

	status, data := app.doJSON(t, http.MethodGet, "/api/auth/me", token, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %+v", status, data)
	}
	if data["data"].(map[string]any)["termo_aceito"] != false {
		t.Fatal("termo_aceito deveria começar false")
	}

	status, data = app.doJSON(t, http.MethodPost, "/api/auth/aceitar-termo", token, nil)
	if status != http.StatusOK {
		t.Fatalf("aceitar-termo: status = %d, want 200: %+v", status, data)
	}

	_, data = app.doJSON(t, http.MethodGet, "/api/auth/me", token, nil)
	inner := data["data"].(map[string]any)
	if inner["termo_aceito"] != true {
		t.Error("termo_aceito deveria ser true após aceitar")
	}
	if inner["data_termo_aceito"] == nil {
		t.Error("data_termo_aceito deveria estar preenchido após aceitar")
	}
}

func TestLogoutHTTP_RevogaRefreshTokenAnterior(t *testing.T) {
	app := newTestApp(t)
	usuarioID, accessToken := app.criarUsuario(t, "Alguem", "MAT-LOGOUT", "cpf-logout", "SenhaForte@123", models.RoleSecretaria)
	refreshAntigo := app.mintToken(t, usuarioID, string(models.RoleSecretaria), "MAT-LOGOUT", appmiddleware.TokenTypeRefresh)

	// Antes do logout, o refresh funciona normalmente.
	status, data := app.doJSON(t, http.MethodPost, "/api/auth/refresh", "", map[string]string{"refresh_token": refreshAntigo})
	if status != http.StatusOK {
		t.Fatalf("refresh antes do logout: status = %d, want 200: %+v", status, data)
	}

	status, data = app.doJSON(t, http.MethodPost, "/api/auth/logout", accessToken, nil)
	if status != http.StatusOK {
		t.Fatalf("logout: status = %d, want 200: %+v", status, data)
	}

	// Depois do logout, o MESMO refresh (emitido antes) deve ser recusado.
	status, data = app.doJSON(t, http.MethodPost, "/api/auth/refresh", "", map[string]string{"refresh_token": refreshAntigo})
	if status != http.StatusUnauthorized {
		t.Errorf("refresh após logout: status = %d, want 401: %+v", status, data)
	}
}

func TestLogoutHTTP_SemToken401(t *testing.T) {
	app := newTestApp(t)
	status, _ := app.doJSON(t, http.MethodPost, "/api/auth/logout", "", nil)
	if status != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", status)
	}
}
