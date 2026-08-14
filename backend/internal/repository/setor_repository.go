package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// SetorRepository não lida com nenhum campo criptografado — nome de
// setor não é dado sensível.
type SetorRepository struct{ db *sqlx.DB }

func NewSetorRepository(db *sqlx.DB) *SetorRepository { return &SetorRepository{db: db} }

func (r *SetorRepository) FindByID(ctx context.Context, id int64) (*models.Setor, error) {
	var s models.Setor
	err := r.db.GetContext(ctx, &s, `SELECT id, nome, ativo, created_at, updated_at FROM setores WHERE id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar setor por id: %w", err)
	}
	return &s, nil
}

// List retorna todos os setores, opcionalmente filtrados por ativo (nil =
// sem filtro) — mesmo padrão de UsuarioRepository.List.
func (r *SetorRepository) List(ctx context.Context, ativoFilter *bool) ([]*models.Setor, error) {
	query := `SELECT id, nome, ativo, created_at, updated_at FROM setores WHERE 1=1`
	args := []any{}
	if ativoFilter != nil {
		query += " AND ativo = ?"
		args = append(args, *ativoFilter)
	}
	query += " ORDER BY nome"

	out := []*models.Setor{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	if err := r.db.SelectContext(ctx, &out, query, args...); err != nil {
		return nil, fmt.Errorf("repository: listar setores: %w", err)
	}
	return out, nil
}

func (r *SetorRepository) Create(ctx context.Context, nome string) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO setores (nome) VALUES (?)`, nome)
	if err != nil {
		if errors.Is(mysqlDuplicateKey(err), ErrDuplicate) {
			return 0, ErrDuplicate
		}
		return 0, fmt.Errorf("repository: inserir setor: %w", err)
	}
	return res.LastInsertId()
}

// Update sobrescreve nome/ativo — mesmo padrão de UsuarioRepository.Update
// (substituição completa dos campos editáveis, sem rota de DELETE:
// desativar é a forma de "remover" um setor sem quebrar as FKs de
// funcionarios/estagiarios que já apontam pra ele).
func (r *SetorRepository) Update(ctx context.Context, id int64, nome string, ativo bool) error {
	res, err := r.db.ExecContext(ctx, `UPDATE setores SET nome = ?, ativo = ? WHERE id = ?`, nome, ativo, id)
	if err != nil {
		if errors.Is(mysqlDuplicateKey(err), ErrDuplicate) {
			return ErrDuplicate
		}
		return fmt.Errorf("repository: atualizar setor: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
