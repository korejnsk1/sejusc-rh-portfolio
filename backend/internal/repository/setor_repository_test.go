package repository

import (
	"context"
	"errors"
	"testing"
)

func TestSetorRepository_CreateAndFindByID(t *testing.T) {
	db, _, _ := setupTestDB(t)
	repo := NewSetorRepository(db)
	ctx := context.Background()

	id, err := repo.Create(ctx, "GTI", nil)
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
	if got.Nome != "GTI" {
		t.Errorf("Nome = %q, want %q", got.Nome, "GTI")
	}
	if !got.Ativo {
		t.Error("Ativo deveria começar true (valor default da coluna)")
	}
}

func TestSetorRepository_FindByID_NaoEncontrado(t *testing.T) {
	db, _, _ := setupTestDB(t)
	repo := NewSetorRepository(db)

	if _, err := repo.FindByID(context.Background(), 999999); !errors.Is(err, ErrNotFound) {
		t.Errorf("FindByID de id inexistente: err = %v, want ErrNotFound", err)
	}
}

func TestSetorRepository_Create_NomeDuplicadoFalha(t *testing.T) {
	db, _, _ := setupTestDB(t)
	repo := NewSetorRepository(db)
	ctx := context.Background()

	if _, err := repo.Create(ctx, "SEAI", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(ctx, "SEAI", nil); !errors.Is(err, ErrDuplicate) {
		t.Errorf("Create com nome duplicado: err = %v, want ErrDuplicate", err)
	}
}

func TestSetorRepository_List_FiltroAtivo(t *testing.T) {
	db, _, _ := setupTestDB(t)
	repo := NewSetorRepository(db)
	ctx := context.Background()

	idAtivo, err := repo.Create(ctx, "Ativo", nil)
	if err != nil {
		t.Fatal(err)
	}
	idInativo, err := repo.Create(ctx, "Inativo", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, idInativo, "Inativo", false, nil); err != nil {
		t.Fatal(err)
	}

	t.Run("sem filtro traz os dois", func(t *testing.T) {
		out, err := repo.List(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 2 {
			t.Errorf("List(nil) = %d resultados, want 2", len(out))
		}
	})

	t.Run("ativo=true só traz o ativo", func(t *testing.T) {
		ativo := true
		out, err := repo.List(ctx, &ativo)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 1 || out[0].ID != idAtivo {
			t.Errorf("List(ativo=true) = %+v, want só id %d", out, idAtivo)
		}
	})

	t.Run("ativo=false só traz o inativo", func(t *testing.T) {
		inativo := false
		out, err := repo.List(ctx, &inativo)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 1 || out[0].ID != idInativo {
			t.Errorf("List(ativo=false) = %+v, want só id %d", out, idInativo)
		}
	})
}

func TestSetorRepository_Update_NaoEncontrado(t *testing.T) {
	db, _, _ := setupTestDB(t)
	repo := NewSetorRepository(db)

	if err := repo.Update(context.Background(), 999999, "Fantasma", true, nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update em id inexistente: err = %v, want ErrNotFound", err)
	}
}

func TestSetorRepository_Update_NomeDuplicadoFalha(t *testing.T) {
	db, _, _ := setupTestDB(t)
	repo := NewSetorRepository(db)
	ctx := context.Background()

	if _, err := repo.Create(ctx, "SEAI", nil); err != nil {
		t.Fatal(err)
	}
	idOutro, err := repo.Create(ctx, "SECEX", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Update(ctx, idOutro, "SEAI", true, nil); !errors.Is(err, ErrDuplicate) {
		t.Errorf("Update pra um nome já usado por outro setor: err = %v, want ErrDuplicate", err)
	}
}
