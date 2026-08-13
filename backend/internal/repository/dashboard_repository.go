package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// DashboardRepository roda as agregações da tela inicial direto em SQL —
// ao contrário dos outros repositórios, não lida com nenhum campo
// criptografado (ver comentário em models.DashboardMetricas), então não
// precisa de crypto.Encryptor nem do blind index key.
type DashboardRepository struct {
	db *sqlx.DB
}

func NewDashboardRepository(db *sqlx.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

// Metricas monta o snapshot atual dos indicadores. Cada contagem é uma
// query separada e simples de propósito — são tabelas pequenas (centenas
// de linhas), e queries simples são mais fáceis de auditar/ajustar do que
// uma única consulta gigante com múltiplos JOINs/subqueries.
func (r *DashboardRepository) Metricas(ctx context.Context) (*models.DashboardMetricas, error) {
	m := &models.DashboardMetricas{}

	if err := r.db.GetContext(ctx, &m.FuncionariosAtivos,
		`SELECT COUNT(*) FROM funcionarios WHERE deleted_at IS NULL AND status = 'ativo'`,
	); err != nil {
		return nil, fmt.Errorf("repository: contar funcionarios ativos: %w", err)
	}

	if err := r.db.GetContext(ctx, &m.EstagiariosAtivos,
		`SELECT COUNT(*) FROM estagiarios WHERE deleted_at IS NULL AND status = 'ativo'`,
	); err != nil {
		return nil, fmt.Errorf("repository: contar estagiarios ativos: %w", err)
	}

	if err := r.db.GetContext(ctx, &m.FuncionariosEmFerias,
		`SELECT COUNT(*) FROM funcionarios WHERE deleted_at IS NULL AND status = 'ferias'`,
	); err != nil {
		return nil, fmt.Errorf("repository: contar funcionarios em ferias: %w", err)
	}

	m.AniversariantesDoMes = []models.AniversarianteResumo{}
	if err := r.db.SelectContext(ctx, &m.AniversariantesDoMes, `
		SELECT id, nome, cargo, DAY(data_nascimento) AS dia
		FROM funcionarios
		WHERE deleted_at IS NULL
		  AND data_nascimento IS NOT NULL
		  AND MONTH(data_nascimento) = MONTH(CURDATE())
		ORDER BY DAY(data_nascimento)
	`); err != nil {
		return nil, fmt.Errorf("repository: listar aniversariantes do mês: %w", err)
	}

	m.EstagiosVencendoEm30Dias = []models.EstagioVencendoResumo{}
	if err := r.db.SelectContext(ctx, &m.EstagiosVencendoEm30Dias, `
		SELECT id, nome, cargo, data_fim_estagio
		FROM estagiarios
		WHERE deleted_at IS NULL
		  AND status = 'ativo'
		  AND data_fim_estagio IS NOT NULL
		  AND data_fim_estagio BETWEEN CURDATE() AND DATE_ADD(CURDATE(), INTERVAL 30 DAY)
		ORDER BY data_fim_estagio
	`); err != nil {
		return nil, fmt.Errorf("repository: listar estágios vencendo: %w", err)
	}

	return m, nil
}
