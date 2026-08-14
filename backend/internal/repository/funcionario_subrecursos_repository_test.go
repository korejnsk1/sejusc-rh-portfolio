package repository

import (
	"context"
	"testing"
	"time"

	"sejuscrh-v4/backend/internal/models"
)

// TestTransferenciaRepository_CriarERealocar cobre o bug real encontrado
// e corrigido: antes, registrar uma transferência só gravava um
// histórico e NÃO mudava o setor atual do funcionário. CriarERealocar
// faz as duas coisas numa transação só.
func TestTransferenciaRepository_CriarERealocar(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	funcRepo := NewFuncionarioRepository(db, enc, blindKey)
	transferenciaRepo := NewTransferenciaRepository(db)
	ctx := context.Background()

	origemID := criarSetorTeste(t, db, "Origem")
	destinoID := criarSetorTeste(t, db, "Destino")

	funcionarioID, err := funcRepo.Create(ctx, novoFuncionarioTeste("Fulano Transferido", "cpf-transf-1", &origemID))
	if err != nil {
		t.Fatalf("criando funcionario: %v", err)
	}

	transferencia := &models.FuncionarioTransferencia{
		FuncionarioID:     funcionarioID,
		DataTransferencia: models.NewDate(time.Now()),
	}
	id, err := transferenciaRepo.CriarERealocar(ctx, transferencia, destinoID, "Destino")
	if err != nil {
		t.Fatalf("CriarERealocar: %v", err)
	}
	if id == 0 {
		t.Fatal("CriarERealocar devolveu id 0")
	}

	// O EFEITO PRINCIPAL: o setor atual do funcionário realmente mudou —
	// não só o histórico.
	got, err := funcRepo.FindByID(ctx, funcionarioID)
	if err != nil {
		t.Fatal(err)
	}
	if got.SetorID == nil || *got.SetorID != destinoID {
		t.Errorf("SetorID do funcionário após a transferência = %v, want %d", got.SetorID, destinoID)
	}
	if got.SecretariaLotacao == nil || *got.SecretariaLotacao != "Destino" {
		t.Errorf("SecretariaLotacao (nome do setor) após a transferência = %v, want %q", got.SecretariaLotacao, "Destino")
	}

	// O histórico grava snapshot de texto do de/para — resolvido pelo
	// próprio método, o cliente nunca manda de_lotacao.
	historico, err := transferenciaRepo.ListByFuncionario(ctx, funcionarioID)
	if err != nil {
		t.Fatal(err)
	}
	if len(historico) != 1 {
		t.Fatalf("ListByFuncionario = %d registros, want 1", len(historico))
	}
	if historico[0].DeLotacao == nil || *historico[0].DeLotacao != "Origem" {
		t.Errorf("DeLotacao = %v, want %q", historico[0].DeLotacao, "Origem")
	}
	if historico[0].ParaLotacao == nil || *historico[0].ParaLotacao != "Destino" {
		t.Errorf("ParaLotacao = %v, want %q", historico[0].ParaLotacao, "Destino")
	}
}

// TestTransferenciaRepository_CriarERealocar_SemSetorAnterior cobre o
// funcionário que nunca teve setor atribuído (setor_id NULL) — de_lotacao
// deve vir nil, não quebrar.
func TestTransferenciaRepository_CriarERealocar_SemSetorAnterior(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	funcRepo := NewFuncionarioRepository(db, enc, blindKey)
	transferenciaRepo := NewTransferenciaRepository(db)
	ctx := context.Background()

	destinoID := criarSetorTeste(t, db, "Destino")

	funcionarioID, err := funcRepo.Create(ctx, novoFuncionarioTeste("Sem Setor", "cpf-transf-2", nil))
	if err != nil {
		t.Fatalf("criando funcionario: %v", err)
	}

	transferencia := &models.FuncionarioTransferencia{FuncionarioID: funcionarioID}
	if _, err := transferenciaRepo.CriarERealocar(ctx, transferencia, destinoID, "Destino"); err != nil {
		t.Fatalf("CriarERealocar: %v", err)
	}

	historico, err := transferenciaRepo.ListByFuncionario(ctx, funcionarioID)
	if err != nil {
		t.Fatal(err)
	}
	if len(historico) != 1 {
		t.Fatalf("ListByFuncionario = %d registros, want 1", len(historico))
	}
	if historico[0].DeLotacao != nil {
		t.Errorf("DeLotacao = %v, want nil (funcionário nunca teve setor)", *historico[0].DeLotacao)
	}

	got, err := funcRepo.FindByID(ctx, funcionarioID)
	if err != nil {
		t.Fatal(err)
	}
	if got.SetorID == nil || *got.SetorID != destinoID {
		t.Errorf("SetorID após a transferência = %v, want %d", got.SetorID, destinoID)
	}
}
