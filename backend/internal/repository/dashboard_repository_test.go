package repository

import (
	"context"
	"testing"
	"time"

	"sejuscrh-v4/backend/internal/models"
)

func TestDashboardRepository_Metricas(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	funcRepo := NewFuncionarioRepository(db, enc, blindKey)
	estRepo := NewEstagiarioRepository(db, enc, blindKey)
	repo := NewDashboardRepository(db)
	ctx := context.Background()

	// funcionários: 2 ativos, 1 em férias, 1 desligado (soft-deleted —
	// não deve contar em nada).
	criarFunc := func(nome, status string) int64 {
		f := novoFuncionarioTeste(nome, "cpf-dash-"+nome, nil)
		f.Status = status
		id, err := funcRepo.Create(ctx, f)
		if err != nil {
			t.Fatalf("criando funcionário %q: %v", nome, err)
		}
		return id
	}
	criarFunc("Ativo Um", "ativo")
	criarFunc("Ativo Dois", "ativo")
	criarFunc("De Ferias", "ferias")
	idDesligado := criarFunc("Sera Desligado", "ativo")
	if err := funcRepo.SoftDelete(ctx, idDesligado); err != nil {
		t.Fatal(err)
	}

	// aniversariante do mês corrente — usa o mês de "agora" pra não
	// depender de uma data fixa que vai ficar desatualizada.
	agora := time.Now()
	nascimento := models.NewDate(time.Date(1990, agora.Month(), 15, 0, 0, 0, 0, time.UTC))
	fAniversariante := novoFuncionarioTeste("Aniversariante Do Mes", "cpf-dash-aniv", nil)
	fAniversariante.DataNascimento = nascimento
	if _, err := funcRepo.Create(ctx, fAniversariante); err != nil {
		t.Fatal(err)
	}
	// funcionário SEM data de nascimento não deveria aparecer nem quebrar a query.
	criarFunc("Sem Data De Nascimento", "ativo")

	// estagiários: 2 ativos, 1 arquivado (não conta em EstagiariosAtivos).
	criarEst := func(nome, status string, dataFim *models.Date) int64 {
		id, err := estRepo.Create(ctx, &models.Estagiario{Nome: nome, Status: status, DataFimEstagio: dataFim})
		if err != nil {
			t.Fatalf("criando estagiário %q: %v", nome, err)
		}
		return id
	}
	criarEst("Estagiario Ativo Um", "ativo", nil)
	fimEmBreve := models.NewDate(agora.AddDate(0, 0, 15)) // dentro da janela de 30 dias
	criarEst("Estagiario Vencendo", "ativo", fimEmBreve)
	fimLonge := models.NewDate(agora.AddDate(0, 0, 90)) // fora da janela
	criarEst("Estagiario Nao Vencendo", "ativo", fimLonge)
	criarEst("Estagiario Arquivado", "arquivado", nil)

	m, err := repo.Metricas(ctx)
	if err != nil {
		t.Fatalf("Metricas: %v", err)
	}

	if m.FuncionariosAtivos != 4 { // Ativo Um, Ativo Dois, Aniversariante, Sem Data (todos status=ativo)
		t.Errorf("FuncionariosAtivos = %d, want 4", m.FuncionariosAtivos)
	}
	if m.FuncionariosEmFerias != 1 {
		t.Errorf("FuncionariosEmFerias = %d, want 1", m.FuncionariosEmFerias)
	}
	if m.EstagiariosAtivos != 3 { // os 3 com status=ativo (Um, Vencendo, Nao Vencendo)
		t.Errorf("EstagiariosAtivos = %d, want 3", m.EstagiariosAtivos)
	}

	if len(m.AniversariantesDoMes) != 1 || m.AniversariantesDoMes[0].Nome != "Aniversariante Do Mes" {
		t.Errorf("AniversariantesDoMes = %+v, want só \"Aniversariante Do Mes\"", m.AniversariantesDoMes)
	}
	if len(m.AniversariantesDoMes) > 0 && m.AniversariantesDoMes[0].Dia != 15 {
		t.Errorf("Dia do aniversariante = %d, want 15", m.AniversariantesDoMes[0].Dia)
	}

	if len(m.EstagiosVencendoEm30Dias) != 1 || m.EstagiosVencendoEm30Dias[0].Nome != "Estagiario Vencendo" {
		t.Errorf("EstagiosVencendoEm30Dias = %+v, want só \"Estagiario Vencendo\"", m.EstagiosVencendoEm30Dias)
	}
}

func TestDashboardRepository_Metricas_BancoVazio(t *testing.T) {
	db, _, _ := setupTestDB(t)
	repo := NewDashboardRepository(db)

	m, err := repo.Metricas(context.Background())
	if err != nil {
		t.Fatalf("Metricas em banco vazio não deveria falhar: %v", err)
	}
	if m.FuncionariosAtivos != 0 || m.EstagiariosAtivos != 0 || m.FuncionariosEmFerias != 0 {
		t.Errorf("contagens em banco vazio deveriam ser todas 0: %+v", m)
	}
	if len(m.AniversariantesDoMes) != 0 {
		t.Errorf("AniversariantesDoMes em banco vazio deveria ser [], got %v", m.AniversariantesDoMes)
	}
	if len(m.EstagiosVencendoEm30Dias) != 0 {
		t.Errorf("EstagiosVencendoEm30Dias em banco vazio deveria ser [], got %v", m.EstagiosVencendoEm30Dias)
	}
}
