package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

type FeriadoRepository struct{ db *sqlx.DB }

func NewFeriadoRepository(db *sqlx.DB) *FeriadoRepository { return &FeriadoRepository{db: db} }

// ListByAno retorna todos os feriados de um ano (usado pelo cálculo de
// dias úteis da folha de frequência).
func (r *FeriadoRepository) ListByAno(ctx context.Context, ano int) ([]*models.Feriado, error) {
	out := []*models.Feriado{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	err := r.db.SelectContext(ctx, &out, `
		SELECT id, estado, data, descricao, ponto_facultativo
		FROM feriados_municipais
		WHERE YEAR(data) = ?
		ORDER BY data
	`, ano)
	if err != nil {
		return nil, fmt.Errorf("repository: listar feriados: %w", err)
	}
	return out, nil
}

func (r *FeriadoRepository) List(ctx context.Context) ([]*models.Feriado, error) {
	out := []*models.Feriado{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	err := r.db.SelectContext(ctx, &out, `
		SELECT id, estado, data, descricao, ponto_facultativo
		FROM feriados_municipais
		ORDER BY data
	`)
	if err != nil {
		return nil, fmt.Errorf("repository: listar feriados: %w", err)
	}
	return out, nil
}

func (r *FeriadoRepository) Create(ctx context.Context, f *models.Feriado) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO feriados_municipais (estado, data, descricao, ponto_facultativo)
		VALUES (?, ?, ?, ?)
	`, f.Estado, f.Data, f.Descricao, f.PontoFacultativo)
	if err != nil {
		if errors.Is(mysqlDuplicateKey(err), ErrDuplicate) {
			return 0, ErrDuplicate
		}
		return 0, fmt.Errorf("repository: inserir feriado: %w", err)
	}
	return res.LastInsertId()
}

func (r *FeriadoRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM feriados_municipais WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("repository: excluir feriado: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
