package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// Nenhuma das três tabelas abaixo tem coluna criptografada (ver
// backend/migrations/000001_init_schema.up.sql) — nome de dependente e
// histórico de lotação/férias não entram na mesma categoria de CPF/dados
// bancários, então os repositórios aqui são CRUD direto, sem
// Encryptor/blind index.

// BeneficiarioRepository gerencia os dependentes de um funcionário.
type BeneficiarioRepository struct{ db *sqlx.DB }

func NewBeneficiarioRepository(db *sqlx.DB) *BeneficiarioRepository {
	return &BeneficiarioRepository{db: db}
}

func (r *BeneficiarioRepository) ListByFuncionario(ctx context.Context, funcionarioID int64) ([]*models.Beneficiario, error) {
	out := []*models.Beneficiario{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	err := r.db.SelectContext(ctx, &out, `
		SELECT id, funcionario_id, nome, parentesco, data_nascimento, created_at, updated_at
		FROM beneficiarios WHERE funcionario_id = ? ORDER BY nome
	`, funcionarioID)
	if err != nil {
		return nil, fmt.Errorf("repository: listar beneficiarios: %w", err)
	}
	return out, nil
}

func (r *BeneficiarioRepository) Create(ctx context.Context, b *models.Beneficiario) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO beneficiarios (funcionario_id, nome, parentesco, data_nascimento) VALUES (?, ?, ?, ?)
	`, b.FuncionarioID, b.Nome, b.Parentesco, b.DataNascimento)
	if err != nil {
		return 0, fmt.Errorf("repository: inserir beneficiario: %w", err)
	}
	return res.LastInsertId()
}

func (r *BeneficiarioRepository) Delete(ctx context.Context, funcionarioID, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM beneficiarios WHERE id = ? AND funcionario_id = ?`, id, funcionarioID)
	if err != nil {
		return fmt.Errorf("repository: excluir beneficiario: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// FeriasRepository gerencia os períodos de férias de um funcionário.
type FeriasRepository struct{ db *sqlx.DB }

func NewFeriasRepository(db *sqlx.DB) *FeriasRepository { return &FeriasRepository{db: db} }

func (r *FeriasRepository) ListByFuncionario(ctx context.Context, funcionarioID int64) ([]*models.FuncionarioFerias, error) {
	out := []*models.FuncionarioFerias{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	err := r.db.SelectContext(ctx, &out, `
		SELECT id, funcionario_id, periodo_aquisicao, periodo_utilizacao, data_inicio, data_fim, tipo, created_at
		FROM funcionario_ferias WHERE funcionario_id = ? ORDER BY created_at DESC
	`, funcionarioID)
	if err != nil {
		return nil, fmt.Errorf("repository: listar ferias: %w", err)
	}
	return out, nil
}

func (r *FeriasRepository) Create(ctx context.Context, f *models.FuncionarioFerias) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO funcionario_ferias (funcionario_id, periodo_aquisicao, periodo_utilizacao, data_inicio, data_fim, tipo)
		VALUES (?, ?, ?, ?, ?, ?)
	`, f.FuncionarioID, f.PeriodoAquisicao, f.PeriodoUtilizacao, f.DataInicio, f.DataFim, f.Tipo)
	if err != nil {
		return 0, fmt.Errorf("repository: inserir ferias: %w", err)
	}
	return res.LastInsertId()
}

func (r *FeriasRepository) Delete(ctx context.Context, funcionarioID, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM funcionario_ferias WHERE id = ? AND funcionario_id = ?`, id, funcionarioID)
	if err != nil {
		return fmt.Errorf("repository: excluir ferias: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// TransferenciaRepository gerencia o histórico de mudança de lotação.
type TransferenciaRepository struct{ db *sqlx.DB }

func NewTransferenciaRepository(db *sqlx.DB) *TransferenciaRepository {
	return &TransferenciaRepository{db: db}
}

func (r *TransferenciaRepository) ListByFuncionario(ctx context.Context, funcionarioID int64) ([]*models.FuncionarioTransferencia, error) {
	out := []*models.FuncionarioTransferencia{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	err := r.db.SelectContext(ctx, &out, `
		SELECT id, funcionario_id, data_transferencia, de_lotacao, para_lotacao, created_at
		FROM funcionario_transferencias WHERE funcionario_id = ? ORDER BY data_transferencia DESC
	`, funcionarioID)
	if err != nil {
		return nil, fmt.Errorf("repository: listar transferencias: %w", err)
	}
	return out, nil
}

// CriarERealocar registra uma transferência E move o funcionário pro novo
// setor, numa transação só — sem isso, criar o histórico não tinha
// nenhum efeito no setor atual do funcionário (bug real encontrado ao
// investigar "mudança de setor"; ver comentário em
// models.FuncionarioTransferencia).
//
// novoSetorID/novoSetorNome já vêm resolvidos e validados pelo handler
// (existe, está ativo) — este método não repete essa checagem de regra
// de negócio, só persiste. de_lotacao é lido do setor ATUAL do
// funcionário aqui dentro (com FOR UPDATE, pra não perder uma corrida
// com outra transferência concorrente do mesmo funcionário) — o cliente
// nunca manda o "de", evita que minta sobre de onde estava vindo.
func (r *TransferenciaRepository) CriarERealocar(ctx context.Context, t *models.FuncionarioTransferencia, novoSetorID int64, novoSetorNome string) (int64, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("repository: iniciar transação de transferência: %w", err)
	}
	// Rollback após um Commit bem-sucedido é um no-op documentado do
	// database/sql (retorna sql.ErrTxDone, que ignoramos de propósito) —
	// padrão recomendado pra garantir que a transação sempre feche, sem
	// precisar de rollback explícito em cada `return` de erro acima.
	defer tx.Rollback()

	var deLotacao *string
	err = tx.GetContext(ctx, &deLotacao, `
		SELECT s.nome FROM funcionarios f
		LEFT JOIN setores s ON s.id = f.setor_id
		WHERE f.id = ? FOR UPDATE
	`, t.FuncionarioID)
	if err != nil {
		return 0, fmt.Errorf("repository: buscar setor atual do funcionario: %w", err)
	}

	t.DeLotacao = deLotacao
	t.ParaLotacao = &novoSetorNome

	res, err := tx.ExecContext(ctx, `
		INSERT INTO funcionario_transferencias (funcionario_id, data_transferencia, de_lotacao, para_lotacao)
		VALUES (?, ?, ?, ?)
	`, t.FuncionarioID, t.DataTransferencia, t.DeLotacao, t.ParaLotacao)
	if err != nil {
		return 0, fmt.Errorf("repository: inserir transferencia: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("repository: obter id da transferencia: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `UPDATE funcionarios SET setor_id = ? WHERE id = ?`, novoSetorID, t.FuncionarioID); err != nil {
		return 0, fmt.Errorf("repository: atualizar setor do funcionario: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("repository: confirmar transferência: %w", err)
	}
	return id, nil
}

func (r *TransferenciaRepository) Delete(ctx context.Context, funcionarioID, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM funcionario_transferencias WHERE id = ? AND funcionario_id = ?`, id, funcionarioID)
	if err != nil {
		return fmt.Errorf("repository: excluir transferencia: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
