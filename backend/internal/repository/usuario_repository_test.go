package repository

import (
	"context"
	"errors"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

// Os valores de CPF usados aqui são strings opacas de teste — o
// repository nunca valida formato de CPF (isso é responsabilidade de
// internal/validate, já coberto em internal/validate/cpf_test.go); aqui o
// que importa é que o valor sobrevive ao ciclo criptografar → gravar →
// ler → decriptografar → comparar, e que o blind index localiza o
// registro certo.

func novoUsuarioTeste(nome, matricula, cpf string, role models.Role) *models.Usuario {
	return &models.Usuario{
		Nome:           nome,
		Matricula:      matricula,
		PasswordHash:   "hash-bcrypt-fake-para-teste",
		Role:           role,
		CPF:            cpf,
		PrimeiroAcesso: true,
	}
}

func TestUsuarioRepository_CreateAndFindByID(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)
	ctx := context.Background()

	u := novoUsuarioTeste("Fulano de Tal", "MAT-001", "cpf-opaco-001", models.RoleAdmin)
	id, err := repo.Create(ctx, u)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if id == 0 {
		t.Fatal("Create devolveu id 0")
	}

	got, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.Nome != u.Nome || got.Matricula != u.Matricula || got.Role != u.Role {
		t.Errorf("FindByID devolveu dados divergentes: %+v", got)
	}
	if got.CPF != u.CPF {
		t.Errorf("CPF não sobreviveu ao ciclo criptografar/decriptografar: got %q, want %q", got.CPF, u.CPF)
	}
	if !got.PrimeiroAcesso {
		t.Error("PrimeiroAcesso deveria ser true (valor default de novoUsuarioTeste)")
	}
}

func TestUsuarioRepository_FindByID_NaoEncontrado(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)

	_, err := repo.FindByID(context.Background(), 999999)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("FindByID de id inexistente: err = %v, want ErrNotFound", err)
	}
}

func TestUsuarioRepository_FindByMatricula(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)
	ctx := context.Background()

	u := novoUsuarioTeste("Ciclana Silva", "MAT-002", "cpf-opaco-002", models.RoleRH)
	if _, err := repo.Create(ctx, u); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.FindByMatricula(ctx, "MAT-002")
	if err != nil {
		t.Fatalf("FindByMatricula: %v", err)
	}
	if got.Nome != "Ciclana Silva" {
		t.Errorf("FindByMatricula devolveu %q, want %q", got.Nome, "Ciclana Silva")
	}

	if _, err := repo.FindByMatricula(ctx, "MAT-INEXISTENTE"); !errors.Is(err, ErrNotFound) {
		t.Errorf("matrícula inexistente: err = %v, want ErrNotFound", err)
	}
}

func TestUsuarioRepository_FindByCPF(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)
	ctx := context.Background()

	u := novoUsuarioTeste("Beltrano Souza", "MAT-003", "cpf-opaco-003", models.RoleSecretaria)
	id, err := repo.Create(ctx, u)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.FindByCPF(ctx, "cpf-opaco-003")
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

func TestUsuarioRepository_Create_MatriculaDuplicadaFalha(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)
	ctx := context.Background()

	if _, err := repo.Create(ctx, novoUsuarioTeste("Primeiro", "MAT-DUP", "cpf-a", models.RoleAdmin)); err != nil {
		t.Fatalf("primeiro Create: %v", err)
	}
	_, err := repo.Create(ctx, novoUsuarioTeste("Segundo", "MAT-DUP", "cpf-b", models.RoleAdmin))
	if !errors.Is(err, ErrDuplicate) {
		t.Errorf("Create com matrícula duplicada: err = %v, want ErrDuplicate", err)
	}
}

func TestUsuarioRepository_Create_CPFDuplicadoFalha(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)
	ctx := context.Background()

	if _, err := repo.Create(ctx, novoUsuarioTeste("Primeiro", "MAT-A", "cpf-duplicado", models.RoleAdmin)); err != nil {
		t.Fatalf("primeiro Create: %v", err)
	}
	_, err := repo.Create(ctx, novoUsuarioTeste("Segundo", "MAT-B", "cpf-duplicado", models.RoleAdmin))
	if !errors.Is(err, ErrDuplicate) {
		t.Errorf("Create com CPF duplicado (mesmo blind index): err = %v, want ErrDuplicate", err)
	}
}

func TestUsuarioRepository_List_Filtros(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)
	ctx := context.Background()

	criar := func(nome, matricula, cpf string, role models.Role) int64 {
		id, err := repo.Create(ctx, novoUsuarioTeste(nome, matricula, cpf, role))
		if err != nil {
			t.Fatalf("Create(%s): %v", nome, err)
		}
		return id
	}
	criar("Admin Ativo", "M1", "c1", models.RoleAdmin)
	idRHInativo := criar("RH Inativo", "M2", "c2", models.RoleRH)
	criar("RH Ativo", "M3", "c3", models.RoleRH)
	if err := repo.UpdateRoleStatus(ctx, idRHInativo, models.RoleRH, false); err != nil {
		t.Fatalf("UpdateRoleStatus: %v", err)
	}

	t.Run("sem filtro traz todos", func(t *testing.T) {
		out, err := repo.List(ctx, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 3 {
			t.Errorf("List(nil, nil) = %d resultados, want 3", len(out))
		}
	})

	t.Run("filtro por role", func(t *testing.T) {
		roleRH := models.RoleRH
		out, err := repo.List(ctx, &roleRH, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 2 {
			t.Errorf("List(role=rh) = %d resultados, want 2", len(out))
		}
	})

	t.Run("filtro por ativo=false", func(t *testing.T) {
		inativo := false
		out, err := repo.List(ctx, nil, &inativo)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 1 || out[0].Nome != "RH Inativo" {
			t.Errorf("List(ativo=false) = %+v, want só \"RH Inativo\"", out)
		}
	})
}

func TestUsuarioRepository_UpdateRoleStatus_NaoEncontrado(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)

	err := repo.UpdateRoleStatus(context.Background(), 999999, models.RoleAdmin, true)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateRoleStatus em id inexistente: err = %v, want ErrNotFound", err)
	}
}

func TestUsuarioRepository_UpdatePassword(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)
	ctx := context.Background()

	id, err := repo.Create(ctx, novoUsuarioTeste("Fulano", "MAT-PWD", "cpf-pwd", models.RoleAdmin))
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdatePassword(ctx, id, "novo-hash-bcrypt", false); err != nil {
		t.Fatalf("UpdatePassword: %v", err)
	}

	got, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.PasswordHash != "novo-hash-bcrypt" {
		t.Errorf("PasswordHash = %q, want %q", got.PasswordHash, "novo-hash-bcrypt")
	}
	if got.PrimeiroAcesso {
		t.Error("PrimeiroAcesso deveria ter virado false após UpdatePassword(..., false)")
	}
}

func TestUsuarioRepository_CountActiveAdmins(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)
	ctx := context.Background()

	idAdmin1, _ := repo.Create(ctx, novoUsuarioTeste("Admin 1", "A1", "c-a1", models.RoleAdmin))
	repo.Create(ctx, novoUsuarioTeste("Admin 2", "A2", "c-a2", models.RoleAdmin))
	repo.Create(ctx, novoUsuarioTeste("RH", "R1", "c-r1", models.RoleRH))

	n, err := repo.CountActiveAdmins(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("CountActiveAdmins() = %d, want 2 (só conta admin ativo)", n)
	}

	// Desativar um admin deve reduzir a contagem — é exatamente essa
	// contagem que o handler usa pra impedir desativar o último admin.
	if err := repo.UpdateRoleStatus(ctx, idAdmin1, models.RoleAdmin, false); err != nil {
		t.Fatal(err)
	}
	n, err = repo.CountActiveAdmins(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("CountActiveAdmins() após desativar 1 admin = %d, want 1", n)
	}
}

func TestUsuarioRepository_Count(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	repo := NewUsuarioRepository(db, enc, blindKey)
	ctx := context.Background()

	n, err := repo.Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("Count() num banco recém-truncado = %d, want 0", n)
	}

	repo.Create(ctx, novoUsuarioTeste("Alguém", "M-COUNT", "cpf-count", models.RoleAdmin))
	n, err = repo.Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("Count() após 1 Create = %d, want 1", n)
	}
}
