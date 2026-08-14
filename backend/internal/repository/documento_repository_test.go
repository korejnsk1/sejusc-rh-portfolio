package repository

import (
	"context"
	"errors"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

func criarFuncionarioFixture(t *testing.T, funcRepo *FuncionarioRepository, nome string) int64 {
	t.Helper()
	id, err := funcRepo.Create(context.Background(), novoFuncionarioTeste(nome, "cpf-fixture-"+nome, nil))
	if err != nil {
		t.Fatalf("criando funcionário fixture %q: %v", nome, err)
	}
	return id
}

// novoDocumentoTeste exige um nomeArmazenado explícito em cada chamada —
// a coluna é UNIQUE no schema (uq_documentos_nome_armazenado), então um
// valor hardcoded reaproveitado por engano entre dois documentos do mesmo
// teste vira ErrDuplicate (foi exatamente o que aconteceu na primeira
// versão deste arquivo, pego rodando os testes).
func novoDocumentoTeste(funcionarioID int64, nomeArmazenado string) *models.Documento {
	tipo := "RG"
	checksum := "abc123"
	tamanho := int64(1024)
	return &models.Documento{
		NomeOriginal:   "documento_teste.pdf",
		NomeArmazenado: nomeArmazenado,
		CaminhoArquivo: "documentos/" + nomeArmazenado,
		ChecksumSHA256: &checksum,
		TamanhoBytes:   &tamanho,
		TipoDocumento:  &tipo,
		FuncionarioID:  &funcionarioID,
		Status:         models.StatusDocumentoAtivo,
	}
}

func TestDocumentoRepository_CreateAndFindByID(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	funcRepo := NewFuncionarioRepository(db, enc, blindKey)
	repo := NewDocumentoRepository(db)
	ctx := context.Background()

	funcionarioID := criarFuncionarioFixture(t, funcRepo, "Dono Do Documento")
	doc := novoDocumentoTeste(funcionarioID, "arm_001.pdf")
	id, err := repo.Create(ctx, doc)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.NomeOriginal != doc.NomeOriginal {
		t.Errorf("NomeOriginal = %q, want %q", got.NomeOriginal, doc.NomeOriginal)
	}
	if got.FuncionarioID == nil || *got.FuncionarioID != funcionarioID {
		t.Errorf("FuncionarioID = %v, want %d", got.FuncionarioID, funcionarioID)
	}
	if got.EstagiarioID != nil {
		t.Errorf("EstagiarioID = %v, want nil (documento é de funcionário)", got.EstagiarioID)
	}
	if got.Status != models.StatusDocumentoAtivo {
		t.Errorf("Status = %q, want %q", got.Status, models.StatusDocumentoAtivo)
	}
	if got.TamanhoBytes == nil || *got.TamanhoBytes != 1024 {
		t.Errorf("TamanhoBytes = %v, want 1024", got.TamanhoBytes)
	}
}

func TestDocumentoRepository_FindByID_NaoEncontrado(t *testing.T) {
	db, _, _ := setupTestDB(t)
	repo := NewDocumentoRepository(db)

	_, err := repo.FindByID(context.Background(), 999999)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("FindByID em id inexistente: err = %v, want ErrNotFound", err)
	}
}

func TestDocumentoRepository_ListByFuncionario_FiltraPorStatus(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	funcRepo := NewFuncionarioRepository(db, enc, blindKey)
	repo := NewDocumentoRepository(db)
	ctx := context.Background()

	funcionarioID := criarFuncionarioFixture(t, funcRepo, "Com Documentos")

	idAtivo, err := repo.Create(ctx, novoDocumentoTeste(funcionarioID, "arm_ativo.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	docArquivado := novoDocumentoTeste(funcionarioID, "arm_arquivado.pdf")
	docArquivado.NomeOriginal = "arquivado.pdf"
	idArquivado, err := repo.Create(ctx, docArquivado)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateStatus(ctx, idArquivado, models.StatusDocumentoArquivado); err != nil {
		t.Fatal(err)
	}

	semArquivados, err := repo.ListByFuncionario(ctx, funcionarioID, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(semArquivados) != 1 || semArquivados[0].ID != idAtivo {
		t.Errorf("ListByFuncionario(incluirTodos=false) = %+v, want só o documento ativo (id=%d)", semArquivados, idAtivo)
	}

	comTodos, err := repo.ListByFuncionario(ctx, funcionarioID, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(comTodos) != 2 {
		t.Errorf("ListByFuncionario(incluirTodos=true) = %d documentos, want 2", len(comTodos))
	}
}

func TestDocumentoRepository_UpdateStatus(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	funcRepo := NewFuncionarioRepository(db, enc, blindKey)
	repo := NewDocumentoRepository(db)
	ctx := context.Background()

	funcionarioID := criarFuncionarioFixture(t, funcRepo, "Status Muda")
	id, err := repo.Create(ctx, novoDocumentoTeste(funcionarioID, "arm_status.pdf"))
	if err != nil {
		t.Fatal(err)
	}

	for _, status := range []string{models.StatusDocumentoArquivado, models.StatusDocumentoAtivo, models.StatusDocumentoRemovido} {
		if err := repo.UpdateStatus(ctx, id, status); err != nil {
			t.Fatalf("UpdateStatus(%q): %v", status, err)
		}
		got, err := repo.FindByID(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != status {
			t.Errorf("Status após UpdateStatus(%q) = %q, want %q", status, got.Status, status)
		}
	}
}

func TestDocumentoRepository_UpdateStatus_NaoEncontrado(t *testing.T) {
	db, _, _ := setupTestDB(t)
	repo := NewDocumentoRepository(db)

	err := repo.UpdateStatus(context.Background(), 999999, models.StatusDocumentoArquivado)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateStatus em id inexistente: err = %v, want ErrNotFound", err)
	}
}

func TestDocumentoRepository_ListByEstagiario(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	estRepo := NewEstagiarioRepository(db, enc, blindKey)
	repo := NewDocumentoRepository(db)
	ctx := context.Background()

	estagiarioID, err := estRepo.Create(ctx, &models.Estagiario{Nome: "Estagiario Com Doc", Status: "ativo"})
	if err != nil {
		t.Fatal(err)
	}

	tipo := "Termo de Compromisso"
	doc := &models.Documento{
		NomeOriginal: "termo.pdf", NomeArmazenado: "arm_termo.pdf",
		CaminhoArquivo: "documentos/arm_termo.pdf", TipoDocumento: &tipo,
		EstagiarioID: &estagiarioID, Status: models.StatusDocumentoAtivo,
	}
	if _, err := repo.Create(ctx, doc); err != nil {
		t.Fatal(err)
	}

	out, err := repo.ListByEstagiario(ctx, estagiarioID, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0].NomeOriginal != "termo.pdf" {
		t.Errorf("ListByEstagiario = %+v, want 1 documento \"termo.pdf\"", out)
	}
	if out[0].FuncionarioID != nil {
		t.Errorf("FuncionarioID = %v, want nil (documento é de estagiário)", out[0].FuncionarioID)
	}
}
