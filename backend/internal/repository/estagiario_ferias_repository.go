package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// EstagiarioFeriasRepository gerencia os períodos de férias de um
// estagiário — mesmo papel de FeriasRepository (funcionário). Tabela sem
// coluna criptografada, mesmo raciocínio do comentário em
// funcionario_subrecursos_repository.go.
type EstagiarioFeriasRepository struct{ db *sqlx.DB }

func NewEstagiarioFeriasRepository(db *sqlx.DB) *EstagiarioFeriasRepository {
	return &EstagiarioFeriasRepository{db: db}
}

func (r *EstagiarioFeriasRepository) ListByEstagiario(ctx context.Context, estagiarioID int64) ([]*models.EstagiarioFerias, error) {
	out := []*models.EstagiarioFerias{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	err := r.db.SelectContext(ctx, &out, `
		SELECT id, estagiario_id, data_inicio, data_fim, tipo, created_at
		FROM estagiario_ferias WHERE estagiario_id = ? ORDER BY created_at DESC
	`, estagiarioID)
	if err != nil {
		return nil, fmt.Errorf("repository: listar ferias de estagiario: %w", err)
	}
	return out, nil
}

func (r *EstagiarioFeriasRepository) Create(ctx context.Context, f *models.EstagiarioFerias) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO estagiario_ferias (estagiario_id, data_inicio, data_fim, tipo) VALUES (?, ?, ?, ?)
	`, f.EstagiarioID, f.DataInicio, f.DataFim, f.Tipo)
	if err != nil {
		return 0, fmt.Errorf("repository: inserir ferias de estagiario: %w", err)
	}
	return res.LastInsertId()
}

func (r *EstagiarioFeriasRepository) Delete(ctx context.Context, estagiarioID, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM estagiario_ferias WHERE id = ? AND estagiario_id = ?`, id, estagiarioID)
	if err != nil {
		return fmt.Errorf("repository: excluir ferias de estagiario: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
