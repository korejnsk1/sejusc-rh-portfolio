package server

import (
	"context"
	"net/http"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

func TestDashboardHTTP_Metricas(t *testing.T) {
	app := newTestApp(t)
	_, token := app.criarUsuario(t, "Qualquer Um", "MAT-DASH", "cpf-dash-http", "SenhaForte@123", models.RoleSecretaria)

	ctx := context.Background()
	if _, err := app.funcionarios.Create(ctx, &models.Funcionario{Nome: "Ativo", Status: "ativo", CPF: "cpf-dash-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.funcionarios.Create(ctx, &models.Funcionario{Nome: "De Ferias", Status: "ferias", CPF: "cpf-dash-2"}); err != nil {
		t.Fatal(err)
	}

	status, data := app.doJSON(t, http.MethodGet, "/api/dashboard/metricas", token, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %+v", status, data)
	}
	inner := data["data"].(map[string]any)
	if inner["funcionarios_ativos"].(float64) != 1 {
		t.Errorf("funcionarios_ativos = %v, want 1", inner["funcionarios_ativos"])
	}
	if inner["funcionarios_em_ferias"].(float64) != 1 {
		t.Errorf("funcionarios_em_ferias = %v, want 1", inner["funcionarios_em_ferias"])
	}
}

func TestBuscaHTTP(t *testing.T) {
	app := newTestApp(t)
	_, token := app.criarUsuario(t, "Qualquer Um", "MAT-BUSCA", "cpf-busca-http", "SenhaForte@123", models.RoleSecretaria)

	ctx := context.Background()
	cargo := "ANALISTA DE SISTEMAS"
	if _, err := app.funcionarios.Create(ctx, &models.Funcionario{Nome: "Alguem Buscavel", Status: "ativo", Cargo: &cargo, CPF: "cpf-busca-http-1"}); err != nil {
		t.Fatal(err)
	}

	t.Run("sem q dá 400", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodGet, "/api/busca", token, nil)
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", status)
		}
	})

	t.Run("busca por cargo encontra o funcionário", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodGet, "/api/busca?q=ANALISTA", token, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		items := inner["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("len(items) = %d, want 1", len(items))
		}
		item := items[0].(map[string]any)
		if item["nome"] != "Alguem Buscavel" {
			t.Errorf("nome = %v, want %q", item["nome"], "Alguem Buscavel")
		}
		if _, temCPF := item["cpf"]; temCPF {
			t.Error("resposta de busca não deveria incluir CPF (ver models.ResultadoBusca)")
		}
	})
}
