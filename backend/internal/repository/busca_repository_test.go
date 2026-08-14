package repository

import (
	"context"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

func TestBuscaRepository_Buscar(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	funcRepo := NewFuncionarioRepository(db, enc, blindKey)
	estRepo := NewEstagiarioRepository(db, enc, blindKey)
	repo := NewBuscaRepository(db)
	ctx := context.Background()

	f := novoFuncionarioTeste("Ana Paula Assessor", "cpf-busca-1", nil)
	matricula := "MAT-BUSCA-1"
	f.Matricula = &matricula
	if _, err := funcRepo.Create(ctx, f); err != nil {
		t.Fatal(err)
	}

	cargoEstagio := "ESTAGIÁRIO"
	if _, err := estRepo.Create(ctx, &models.Estagiario{Nome: "Bruno Estagiario Assessor", Cargo: &cargoEstagio, Status: "ativo"}); err != nil {
		t.Fatal(err)
	}

	// Não deveria aparecer em nenhuma busca por "Assessor": funcionário
	// desligado (soft delete) e um terceiro registro sem relação nenhuma.
	fSemRelacao := novoFuncionarioTeste("Carlos Sem Relacao", "cpf-busca-2", nil)
	cargoDiferente := "MOTORISTA" // não deve casar com a busca por "Assessor" abaixo
	fSemRelacao.Cargo = &cargoDiferente
	idDesligado, err := funcRepo.Create(ctx, fSemRelacao)
	if err != nil {
		t.Fatal(err)
	}
	_ = idDesligado

	t.Run("busca por nome cruza funcionário e estagiário", func(t *testing.T) {
		out, err := repo.Buscar(ctx, "Assessor", 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 2 {
			t.Fatalf("Buscar(\"Assessor\") = %d resultados, want 2: %+v", len(out), out)
		}
		// ordenado por nome: "Ana..." antes de "Bruno...".
		if out[0].Nome != "Ana Paula Assessor" || out[1].Nome != "Bruno Estagiario Assessor" {
			t.Errorf("ordem/conteúdo inesperado: %+v", out)
		}
		if out[0].Tipo != "funcionario" || out[1].Tipo != "estagiario" {
			t.Errorf("Tipo incorreto: %+v", out)
		}
	})

	t.Run("busca por matrícula (só funcionário)", func(t *testing.T) {
		out, err := repo.Buscar(ctx, "MAT-BUSCA-1", 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 1 || out[0].Nome != "Ana Paula Assessor" {
			t.Errorf("Buscar por matrícula = %+v, want só \"Ana Paula Assessor\"", out)
		}
	})

	t.Run("busca sem correspondência devolve lista vazia (nunca nil)", func(t *testing.T) {
		out, err := repo.Buscar(ctx, "TermoQueNaoBateComNada", 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 0 {
			t.Errorf("Buscar sem correspondência = %+v, want []", out)
		}
		// Bug real pego rodando o teste de HTTP correspondente: um slice
		// nil serializa como `null` no JSON, não `[]` — quebraria
		// qualquer código de frontend que chame .map()/.length sem
		// checar null antes. Ver mesma correção em outros repositórios
		// (documento, feriado, audit_log, beneficiario, ferias,
		// transferencia).
		if out == nil {
			t.Error("Buscar sem correspondência devolveu slice nil — precisa ser [] não-nil (serializa como \"null\" no JSON)")
		}
	})

	t.Run("registro soft-deleted não aparece", func(t *testing.T) {
		if err := funcRepo.SoftDelete(ctx, idDesligado); err != nil {
			t.Fatal(err)
		}
		out, err := repo.Buscar(ctx, "Sem Relacao", 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 0 {
			t.Errorf("Buscar por funcionário desligado = %+v, want [] (soft-deleted não deveria aparecer)", out)
		}
	})

	t.Run("limit é respeitado", func(t *testing.T) {
		out, err := repo.Buscar(ctx, "Assessor", 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 1 {
			t.Errorf("Buscar com limit=1 devolveu %d resultados, want 1", len(out))
		}
	})
}
