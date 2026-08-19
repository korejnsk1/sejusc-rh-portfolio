package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

// TestFrequenciaEstagiarioHTTP_GerarBaixarZip é o equivalente, pro
// período "21 a 20" de estagiário, do que já se verifica manualmente
// (curl) pra frequência de funcionário — ver BACKLOG.md item 6. Cobre a
// ponta a ponta real: gerar grava em disco e registra no banco, baixar
// serve o PDF de volta, e o lote por setor agrupa os estagiários ativos.
func TestFrequenciaEstagiarioHTTP_GerarBaixarZip(t *testing.T) {
	app := newTestApp(t)
	_, tokenRH := app.criarUsuario(t, "RH Frequência Estagiário", "MAT-RH-FREQEST", "cpf-rh-freqest", "SenhaForte@123", models.RoleRH)

	setorID, err := app.setores.Create(context.Background(), "SEAI Estágio", nil)
	if err != nil {
		t.Fatal(err)
	}

	var estagiarioID float64

	t.Run("criar estagiário", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/estagiarios", tokenRH, map[string]any{
			"nome": "Estagiário Frequência", "cargo": "Estagiário de TI", "setor_id": setorID, "status": "ativo",
		})
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		estagiarioID = inner["id"].(float64)
		if estagiarioID == 0 {
			t.Fatal("id retornado é 0")
		}
	})

	t.Run("baixar antes de gerar dá 404", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodGet, "/api/estagiarios/"+itoa(estagiarioID)+"/frequencia?ano=2026&mes=8", tokenRH, nil)
		if status != http.StatusNotFound {
			t.Errorf("status = %d, want 404", status)
		}
	})

	t.Run("secretaria não gera (403)", func(t *testing.T) {
		_, tokenSecretaria := app.criarUsuario(t, "Secretaria Freq Estagiário", "MAT-SEC-FREQEST", "cpf-sec-freqest", "SenhaForte@123", models.RoleSecretaria)
		status, _ := app.doJSON(t, http.MethodPost, "/api/estagiarios/"+itoa(estagiarioID)+"/frequencia/gerar?ano=2026&mes=8", tokenSecretaria, nil)
		if status != http.StatusForbidden {
			t.Errorf("status = %d, want 403", status)
		}
	})

	t.Run("gerar folha individual (período 21/08 a 20/09)", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/estagiarios/"+itoa(estagiarioID)+"/frequencia/gerar?ano=2026&mes=8", tokenRH, nil)
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %+v", status, data)
		}
	})

	t.Run("baixar depois de gerar devolve um PDF de verdade", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/estagiarios/"+itoa(estagiarioID)+"/frequencia?ano=2026&mes=8", nil)
		req.Header.Set("Authorization", "Bearer "+tokenRH)
		rec := httptest.NewRecorder()
		app.router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/pdf" {
			t.Errorf("Content-Type = %q, want application/pdf", ct)
		}
		// "%PDF" é a assinatura de todo arquivo PDF válido — não confia só
		// no Content-Type/status, confere o conteúdo de verdade (mesmo
		// espírito de "nunca confiar sem checar de verdade" já usado pra
		// frequência de funcionário, ver BACKLOG.md item 6).
		body := rec.Body.Bytes()
		if len(body) < 4 || string(body[:4]) != "%PDF" {
			t.Errorf("corpo não começa com a assinatura %%PDF (len=%d)", len(body))
		}
	})

	t.Run("gerar lote por setor", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/frequencia/zip/estagiarios?ano=2026&mes=8&setor_id="+itoa(float64(setorID)), tokenRH, nil)
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		if total, _ := inner["total_estagiarios"].(float64); total != 1 {
			t.Errorf("total_estagiarios = %v, want 1", inner["total_estagiarios"])
		}
	})

	t.Run("lote aparece na listagem geral, distinguível por tipo", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodGet, "/api/frequencia/zip?secretaria_lotacao=SEAI+Estágio", tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		items := inner["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("len(items) = %d, want 1: %+v", len(items), items)
		}
		item := items[0].(map[string]any)
		if item["tipo"] != "frequencia_estagiario" {
			t.Errorf("tipo = %v, want %q", item["tipo"], "frequencia_estagiario")
		}
	})

	t.Run("setor sem estagiário ativo dá 404 no lote", func(t *testing.T) {
		outroSetorID, err := app.setores.Create(context.Background(), "Setor Vazio Estágio", nil)
		if err != nil {
			t.Fatal(err)
		}
		status, _ := app.doJSON(t, http.MethodPost, "/api/frequencia/zip/estagiarios?ano=2026&mes=8&setor_id="+itoa(float64(outroSetorID)), tokenRH, nil)
		if status != http.StatusNotFound {
			t.Errorf("status = %d, want 404", status)
		}
	})
}
