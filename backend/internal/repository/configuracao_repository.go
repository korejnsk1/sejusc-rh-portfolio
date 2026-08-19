package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// ConfiguracaoRepository lê/escreve a linha única (id=1) de configuracoes
// — ver migration 000005_configuracoes.
type ConfiguracaoRepository struct{ db *sqlx.DB }

func NewConfiguracaoRepository(db *sqlx.DB) *ConfiguracaoRepository {
	return &ConfiguracaoRepository{db: db}
}

func (r *ConfiguracaoRepository) Get(ctx context.Context) (*models.Configuracao, error) {
	var c models.Configuracao
	err := r.db.GetContext(ctx, &c, `
		SELECT id, painel_bi_url, updated_por, updated_at FROM configuracoes WHERE id = 1
	`)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar configuracoes: %w", err)
	}
	return &c, nil
}

func (r *ConfiguracaoRepository) UpdatePainelBIURL(ctx context.Context, url string, updatedPor int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE configuracoes SET painel_bi_url = ?, updated_por = ? WHERE id = 1
	`, url, updatedPor)
	if err != nil {
		return fmt.Errorf("repository: atualizar painel_bi_url: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
