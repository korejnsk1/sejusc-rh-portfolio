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

const setorColumns = `id, nome, setor_pai_id, ativo, created_at, updated_at`

func (r *SetorRepository) FindByID(ctx context.Context, id int64) (*models.Setor, error) {
	var s models.Setor
	err := r.db.GetContext(ctx, &s, `SELECT `+setorColumns+` FROM setores WHERE id = ?`, id)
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
	query := `SELECT ` + setorColumns + ` FROM setores WHERE 1=1`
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

func (r *SetorRepository) Create(ctx context.Context, nome string, setorPaiID *int64) (int64, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO setores (nome, setor_pai_id) VALUES (?, ?)`, nome, setorPaiID)
	if err != nil {
		if errors.Is(mysqlDuplicateKey(err), ErrDuplicate) {
			return 0, ErrDuplicate
		}
		return 0, fmt.Errorf("repository: inserir setor: %w", err)
	}
	return res.LastInsertId()
}

// Update sobrescreve nome/ativo/setor_pai_id — mesmo padrão de
// UsuarioRepository.Update (substituição completa dos campos editáveis,
// sem rota de DELETE: desativar é a forma de "remover" um setor sem
// quebrar as FKs de funcionarios/estagiarios que já apontam pra ele).
func (r *SetorRepository) Update(ctx context.Context, id int64, nome string, ativo bool, setorPaiID *int64) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE setores SET nome = ?, ativo = ?, setor_pai_id = ? WHERE id = ?`, nome, ativo, setorPaiID, id)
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

// maxProfundidadeHierarquiaSetor limita quantos níveis ResolverExecutivaPasta
// sobe antes de desistir — proteção contra um ciclo acidental na cadeia de
// setor_pai_id (ex.: admin engana e faz A apontar pra B e B apontar de
// volta pra A), que sem isso viraria um loop infinito. 20 níveis é bem
// mais que qualquer organograma real precisaria.
const maxProfundidadeHierarquiaSetor = 20

// ResolverExecutivaPasta sobe a cadeia de setor_pai_id a partir de
// `setorID` até achar o setor de TOPO (sem pai) e devolve o NOME dele —
// é o campo "EXECUTIVA/PASTA" da Ficha Funcional (ver
// migrations/000007_ficha_funcional). Se o próprio setor já não tem pai,
// devolve o nome dele mesmo (já é de topo). Setor sem hierarquia
// cadastrada (caso comum logo após a migration, com os 145 setores
// herdados do texto livre) devolve só o próprio nome — degrada bem, sem
// erro nenhum.
func (r *SetorRepository) ResolverExecutivaPasta(ctx context.Context, setorID int64) (string, error) {
	atual, err := r.FindByID(ctx, setorID)
	if err != nil {
		return "", err
	}
	for i := 0; i < maxProfundidadeHierarquiaSetor && atual.SetorPaiID != nil; i++ {
		pai, err := r.FindByID(ctx, *atual.SetorPaiID)
		if errors.Is(err, ErrNotFound) {
			// pai referenciado não existe mais (não deveria acontecer —
			// FK impede, mas ON DELETE SET NULL no futuro pai poderia
			// deixar um id órfão numa janela de corrida improvável).
			// Degrada pro último setor válido encontrado.
			break
		}
		if err != nil {
			return "", err
		}
		atual = pai
	}
	return atual.Nome, nil
}
