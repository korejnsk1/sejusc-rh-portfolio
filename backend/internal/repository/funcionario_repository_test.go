package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// criarSetorTeste cadastra um setor de teste e devolve o id — funcionarios
// agora referenciam setor_id por FK (ver migrations/000004_setores), não
// mais um texto livre.
func criarSetorTeste(t *testing.T, db *sqlx.DB, nome string) int64 {
	t.Helper()
	id, err := NewSetorRepository(db).Create(context.Background(), nome, nil)
	if err != nil {
		t.Fatalf("criarSetorTeste(%s): %v", nome, err)
	}
	return id
}

func novoFuncionarioTeste(nome, cpf string, setorID *int64) *models.Funcionario {
	cargo := "ASSESSOR I"
	status := "ativo"
	return &models.Funcionario{
		Nome:     nome,
		Cargo:    &cargo,
		SetorID:  setorID,
		Status:   status,
		CPF:      cpf,
		RG:       "1234567 SSP/AM",
		Telefone: "(92) 99999-0000",
		Endereco: "Rua de Teste, 123",
	}
}

func TestFuncionarioRepository_CreateAndFindByID(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()
	setorID := criarSetorTeste(t, db, "GTI")

	f := novoFuncionarioTeste("Fulano de Tal", "cpf-func-001", &setorID)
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
	if got.SetorID == nil || *got.SetorID != setorID {
		t.Errorf("SetorID = %v, want %d", got.SetorID, setorID)
	}
	if got.SecretariaLotacao == nil || *got.SecretariaLotacao != "GTI" {
		t.Errorf("SecretariaLotacao (nome do setor via JOIN) = %v, want %q", got.SecretariaLotacao, "GTI")
	}
}

func TestFuncionarioRepository_FindByCPF(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()
	setorID := criarSetorTeste(t, db, "GTI")

	id, err := repo.Create(ctx, novoFuncionarioTeste("Ciclana Silva", "cpf-func-002", &setorID))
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
	setorID := criarSetorTeste(t, db, "GTI")

	if _, err := repo.Create(ctx, novoFuncionarioTeste("Primeiro", "cpf-dup", &setorID)); err != nil {
		t.Fatal(err)
	}
	_, err := repo.Create(ctx, novoFuncionarioTeste("Segundo", "cpf-dup", &setorID))
	if !errors.Is(err, ErrDuplicate) {
		t.Errorf("Create com CPF duplicado: err = %v, want ErrDuplicate", err)
	}
}

func TestFuncionarioRepository_List_Filtros(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewFuncionarioRepository(db, enc, blindKey)
	ctx := context.Background()
	gtiID := criarSetorTeste(t, db, "GTI")
	secexID := criarSetorTeste(t, db, "SECEX")

	criar := func(nome, cargo string, setorID int64, status, vinculo, cpf string) {
		f := novoFuncionarioTeste(nome, cpf, &setorID)
		f.Cargo = &cargo
		f.Status = status
		if vinculo != "" {
			f.Vinculo = &vinculo
		}
		if _, err := repo.Create(ctx, f); err != nil {
			t.Fatalf("Create(%s): %v", nome, err)
		}
	}
	criar("Ana Ativa GTI", "ASSESSOR I", gtiID, "ativo", "efetivo", "cpf-l1")
	criar("Bruno Ferias GTI", "ASSESSOR II", gtiID, "ferias", "comissionado", "cpf-l2")
	criar("Carla Ativa SECEX", "ASSESSOR I", secexID, "ativo", "efetivo", "cpf-l3")

	tests := []struct {
		nome   string
		filtro FuncionarioFilter
		want   int
	}{
		{"sem filtro", FuncionarioFilter{Limit: 10}, 3},
		{"por nome (LIKE parcial)", FuncionarioFilter{Nome: "Ativa", Limit: 10}, 2},
		{"por cargo exato", FuncionarioFilter{Cargo: "ASSESSOR I", Limit: 10}, 2},
		{"por setor", FuncionarioFilter{SetorID: &gtiID, Limit: 10}, 2},
		{"por status", FuncionarioFilter{Status: "ferias", Limit: 10}, 1},
		{"por vínculo", FuncionarioFilter{Vinculo: "comissionado", Limit: 10}, 1},
		{"combinando nome+setor", FuncionarioFilter{Nome: "Ativa", SetorID: &gtiID, Limit: 10}, 1},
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
	setorID := criarSetorTeste(t, db, "GTI")

	for i := 0; i < 5; i++ {
		nome := string(rune('A' + i))
		if _, err := repo.Create(ctx, novoFuncionarioTeste(nome, "cpf-pag-"+nome, &setorID)); err != nil {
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
	setorID := criarSetorTeste(t, db, "GTI")

	id, err := repo.Create(ctx, novoFuncionarioTeste("Vai Ser Desligado", "cpf-sd", &setorID))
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
	setorID := criarSetorTeste(t, db, "GTI")

	// Existe mas nunca foi desligado — Restore filtra deleted_at IS NOT
	// NULL, então também deve dar ErrNotFound aqui.
	id, err := repo.Create(ctx, novoFuncionarioTeste("Nunca Desligado", "cpf-nd", &setorID))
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
	setorID := criarSetorTeste(t, db, "GTI")

	f := novoFuncionarioTeste("Nome Original", "cpf-upd", &setorID)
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
	setorID := criarSetorTeste(t, db, "GTI")

	f := novoFuncionarioTeste("Fantasma", "cpf-fantasma", &setorID)
	if err := repo.Update(context.Background(), 999999, f); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update em id inexistente: err = %v, want ErrNotFound", err)
	}
}
