package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// BuscaRepository não lida com nenhum campo criptografado (ver comentário
// em models.ResultadoBusca) — só nome/matrícula/cargo, nenhum sensível o
// bastante pra justificar tocar internal/crypto.
type BuscaRepository struct{ db *sqlx.DB }

func NewBuscaRepository(db *sqlx.DB) *BuscaRepository { return &BuscaRepository{db: db} }

// Buscar procura funcionários e estagiários cujo nome, matrícula (só
// funcionário — estagiário nunca teve esse campo, nem no V3) ou cargo
// contenham `termo` (case-insensitive — collation do schema já é _ci),
// devolvendo os dois tipos já mesclados e ordenados por nome, até
// `limit` resultados no total.
//
// A UNION ALL interna limita cada tabela a `limit` linhas antes de
// mesclar — evita que uma tabela grande "afogue" a outra antes do corte
// final; a query externa então ordena o conjunto combinado e aplica o
// limite de verdade.
func (r *BuscaRepository) Buscar(ctx context.Context, termo string, limit int) ([]models.ResultadoBusca, error) {
	like := "%" + termo + "%"
	out := []models.ResultadoBusca{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	err := r.db.SelectContext(ctx, &out, `
		SELECT * FROM (
			(SELECT 'funcionario' AS tipo, id, nome, matricula, cargo, secretaria_lotacao, status
			 FROM funcionarios
			 WHERE deleted_at IS NULL
			   AND (nome LIKE ? OR matricula LIKE ? OR cargo LIKE ?)
			 ORDER BY nome
			 LIMIT ?)
			UNION ALL
			(SELECT 'estagiario' AS tipo, id, nome, NULL AS matricula, cargo, secretaria_lotacao, status
			 FROM estagiarios
			 WHERE deleted_at IS NULL
			   AND (nome LIKE ? OR cargo LIKE ?)
			 ORDER BY nome
			 LIMIT ?)
		) unificado
		ORDER BY nome
		LIMIT ?
	`, like, like, like, limit, like, like, limit, limit)
	if err != nil {
		return nil, fmt.Errorf("repository: buscar: %w", err)
	}
	return out, nil
}
