package repository

import (
	"context"
	"errors"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

func novoFuncionarioTeste(nome, cpf string) *models.Funcionario {
	cargo := "ASSESSOR I"
	lotacao := "GTI"
	status := "ativo"
	return &models.Funcionario{
		Nome:              nome,
		Cargo:             &cargo,
		SecretariaLotacao: &lotacao,
		Status:            status,
		CPF:               cpf,
		RG:                "1234567 SSP/AM",
		Telefone:          "(92) 99999-0000",
		Endereco:          "Rua de Teste, 123",
	}
}

func TestFuncionarioRepository_CreateAndFindByID(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()

	f := novoFuncionarioTeste("Fulano de Tal", "cpf-func-001")
	id, err := repo.Create(ctx, f)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.Nome != f.Nome {
		t.Errorf("Nome = %q, want %q", got.Nome, f.Nome)
	}
	if got.CPF != f.CPF {
		t.Errorf("CPF (roundtrip criptografado) = %q, want %q", got.CPF, f.CPF)
	}
	if got.RG != f.RG {
		t.Errorf("RG (roundtrip criptografado) = %q, want %q", got.RG, f.RG)
	}
	if got.Telefone != f.Telefone {
		t.Errorf("Telefone (roundtrip criptografado) = %q, want %q", got.Telefone, f.Telefone)
	}
	if got.Cargo == nil || *got.Cargo != *f.Cargo {
		t.Errorf("Cargo = %v, want %v", got.Cargo, f.Cargo)
	}
	if got.Status != "ativo" {
		t.Errorf("Status = %q, want %q", got.Status, "ativo")
	}
}

func TestFuncionarioRepository_FindByCPF(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()

	id, err := repo.Create(ctx, novoFuncionarioTeste("Ciclana Silva", "cpf-func-002"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := repo.FindByCPF(ctx, "cpf-func-002")
	if err != nil {
		t.Fatalf("FindByCPF: %v", err)
	}
	if got.ID != id {
		t.Errorf("FindByCPF devolveu id %d, want %d", got.ID, id)
	}

	if _, err := repo.FindByCPF(ctx, "cpf-que-nao-existe"); !errors.Is(err, ErrNotFound) {
		t.Errorf("CPF inexistente: err = %v, want ErrNotFound", err)
	}
}

func TestFuncionarioRepository_Create_CPFDuplicadoFalha(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()

	if _, err := repo.Create(ctx, novoFuncionarioTeste("Primeiro", "cpf-dup")); err != nil {
		t.Fatal(err)
	}
	_, err := repo.Create(ctx, novoFuncionarioTeste("Segundo", "cpf-dup"))
	if !errors.Is(err, ErrDuplicate) {
		t.Errorf("Create com CPF duplicado: err = %v, want ErrDuplicate", err)
	}
}

func TestFuncionarioRepository_List_Filtros(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()

	criar := func(nome, cargo, lotacao, status, vinculo, cpf string) {
		f := novoFuncionarioTeste(nome, cpf)
		f.Cargo = &cargo
		f.SecretariaLotacao = &lotacao
		f.Status = status
		if vinculo != "" {
			f.Vinculo = &vinculo
		}
		if _, err := repo.Create(ctx, f); err != nil {
			t.Fatalf("Create(%s): %v", nome, err)
		}
	}
	criar("Ana Ativa GTI", "ASSESSOR I", "GTI", "ativo", "efetivo", "cpf-l1")
	criar("Bruno Ferias GTI", "ASSESSOR II", "GTI", "ferias", "comissionado", "cpf-l2")
	criar("Carla Ativa SECEX", "ASSESSOR I", "SECEX", "ativo", "efetivo", "cpf-l3")

	tests := []struct {
		nome   string
		filtro FuncionarioFilter
		want   int
	}{
		{"sem filtro", FuncionarioFilter{Limit: 10}, 3},
		{"por nome (LIKE parcial)", FuncionarioFilter{Nome: "Ativa", Limit: 10}, 2},
		{"por cargo exato", FuncionarioFilter{Cargo: "ASSESSOR I", Limit: 10}, 2},
		{"por lotação", FuncionarioFilter{SecretariaLotacao: "GTI", Limit: 10}, 2},
		{"por status", FuncionarioFilter{Status: "ferias", Limit: 10}, 1},
		{"por vínculo", FuncionarioFilter{Vinculo: "comissionado", Limit: 10}, 1},
		{"combinando nome+lotação", FuncionarioFilter{Nome: "Ativa", SecretariaLotacao: "GTI", Limit: 10}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			out, total, err := repo.List(ctx, tt.filtro)
			if err != nil {
				t.Fatal(err)
			}
			if len(out) != tt.want {
				t.Errorf("List(%+v): len(out) = %d, want %d", tt.filtro, len(out), tt.want)
			}
			if int(total) != tt.want {
				t.Errorf("List(%+v): total = %d, want %d", tt.filtro, total, tt.want)
			}
		})
	}
}

func TestFuncionarioRepository_List_Paginacao(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		nome := string(rune('A' + i))
		if _, err := repo.Create(ctx, novoFuncionarioTeste(nome, "cpf-pag-"+nome)); err != nil {
			t.Fatal(err)
		}
	}

	pagina1, total, err := repo.List(ctx, FuncionarioFilter{Limit: 2, Offset: 0})
	if err != nil {
		t.Fatal(err)
	}
	if len(pagina1) != 2 {
		t.Errorf("página 1: len = %d, want 2", len(pagina1))
	}
	if total != 5 {
		t.Errorf("total deve contar TODOS os registros, ignorando limit/offset: total = %d, want 5", total)
	}

	pagina2, _, err := repo.List(ctx, FuncionarioFilter{Limit: 2, Offset: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(pagina2) != 2 {
		t.Errorf("página 2: len = %d, want 2", len(pagina2))
	}
	if pagina1[0].ID == pagina2[0].ID {
		t.Error("página 1 e página 2 trouxeram o mesmo primeiro registro — offset não está funcionando")
	}
}

func TestFuncionarioRepository_SoftDeleteEIncluirDesligados(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()

	id, err := repo.Create(ctx, novoFuncionarioTeste("Vai Ser Desligado", "cpf-sd"))
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.SoftDelete(ctx, id); err != nil {
		t.Fatalf("SoftDelete: %v", err)
	}

	// FindByID filtra deleted_at IS NULL — depois do soft delete, o
	// registro "some" das buscas normais (mesmo existindo na tabela).
	if _, err := repo.FindByID(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("FindByID após SoftDelete: err = %v, want ErrNotFound", err)
	}

	semDesligados, _, err := repo.List(ctx, FuncionarioFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(semDesligados) != 0 {
		t.Errorf("List sem IncluirDesligados após soft delete: len = %d, want 0", len(semDesligados))
	}

	comDesligados, _, err := repo.List(ctx, FuncionarioFilter{Limit: 10, IncluirDesligados: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(comDesligados) != 1 {
		t.Fatalf("List com IncluirDesligados=true: len = %d, want 1", len(comDesligados))
	}
	if comDesligados[0].Status != "desligado" {
		t.Errorf("status após SoftDelete = %q, want %q", comDesligados[0].Status, "desligado")
	}

	// Restore deve reverter os dois efeitos.
	if err := repo.Restore(ctx, id); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	restaurado, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID após Restore: %v", err)
	}
	if restaurado.Status != "ativo" {
		t.Errorf("status após Restore = %q, want %q", restaurado.Status, "ativo")
	}
}

func TestFuncionarioRepository_SoftDelete_NaoEncontrado(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)

	if err := repo.SoftDelete(context.Background(), 999999); !errors.Is(err, ErrNotFound) {
		t.Errorf("SoftDelete em id inexistente: err = %v, want ErrNotFound", err)
	}
}

func TestFuncionarioRepository_Restore_NaoEncontrado(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()

	// Existe mas nunca foi desligado — Restore filtra deleted_at IS NOT
	// NULL, então também deve dar ErrNotFound aqui.
	id, err := repo.Create(ctx, novoFuncionarioTeste("Nunca Desligado", "cpf-nd"))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Restore(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Errorf("Restore em registro nunca desligado: err = %v, want ErrNotFound", err)
	}
}

func TestFuncionarioRepository_Update(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()

	f := novoFuncionarioTeste("Nome Original", "cpf-upd")
	id, err := repo.Create(ctx, f)
	if err != nil {
		t.Fatal(err)
	}

	f.Nome = "Nome Atualizado"
	novoTelefone := "(92) 98888-1111"
	f.Telefone = novoTelefone
	if err := repo.Update(ctx, id, f); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Nome != "Nome Atualizado" {
		t.Errorf("Nome após Update = %q, want %q", got.Nome, "Nome Atualizado")
	}
	if got.Telefone != novoTelefone {
		t.Errorf("Telefone (recriptografado) após Update = %q, want %q", got.Telefone, novoTelefone)
	}
	// CPF não muda no teste, mas o roundtrip criptografado precisa
	// continuar batendo — Update recriptografa TODOS os campos sensíveis,
	// não só os que mudaram.
	if got.CPF != f.CPF {
		t.Errorf("CPF após Update = %q, want %q", got.CPF, f.CPF)
	}
}

func TestFuncionarioRepository_Update_NaoEncontrado(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)

	f := novoFuncionarioTeste("Fantasma", "cpf-fantasma")
	if err := repo.Update(context.Background(), 999999, f); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update em id inexistente: err = %v, want ErrNotFound", err)
	}
}
