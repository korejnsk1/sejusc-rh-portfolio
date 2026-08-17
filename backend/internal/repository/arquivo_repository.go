package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// ArquivoPDFRepository rastreia as folhas de frequência individuais já
// geradas (só o caminho no disco — ver internal/frequencia/storage.go
// pra onde o arquivo de verdade fica).
type ArquivoPDFRepository struct{ db *sqlx.DB }

func NewArquivoPDFRepository(db *sqlx.DB) *ArquivoPDFRepository { return &ArquivoPDFRepository{db: db} }

func (r *ArquivoPDFRepository) Create(ctx context.Context, a *models.ArquivoPDF) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO arquivos_pdf (funcionario_id, caminho_pdf) VALUES (?, ?)
	`, a.FuncionarioID, a.CaminhoPDF)
	if err != nil {
		return 0, fmt.Errorf("repository: registrar arquivo_pdf: %w", err)
	}
	return res.LastInsertId()
}

// FindLatestByFuncionarioAndPath localiza o registro mais recente com
// exatamente esse caminho — usado pra checar se uma folha já foi gerada
// pra aquele funcionário/mês/ano antes de gerar de novo (ver
// internal/frequencia, que monta o caminho incluindo ano-mês).
func (r *ArquivoPDFRepository) FindByPath(ctx context.Context, caminho string) (*models.ArquivoPDF, error) {
	var out models.ArquivoPDF
	err := r.db.GetContext(ctx, &out, `
		SELECT id, funcionario_id, caminho_pdf, created_at FROM arquivos_pdf
		WHERE caminho_pdf = ? ORDER BY created_at DESC LIMIT 1
	`, caminho)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar arquivo_pdf por caminho: %w", err)
	}
	return &out, nil
}

func (r *ArquivoPDFRepository) FindByID(ctx context.Context, id int64) (*models.ArquivoPDF, error) {
	var out models.ArquivoPDF
	err := r.db.GetContext(ctx, &out, `
		SELECT id, funcionario_id, caminho_pdf, created_at FROM arquivos_pdf WHERE id = ?
	`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar arquivo_pdf: %w", err)
	}
	return &out, nil
}

// ArquivoPDFEstagiarioRepository espelha ArquivoPDFRepository, mas grava
// em `arquivos_pdf_estagiario` (ver migrations/000006 pro motivo de ser
// uma tabela própria em vez de reaproveitar `arquivos_pdf`).
type ArquivoPDFEstagiarioRepository struct{ db *sqlx.DB }

func NewArquivoPDFEstagiarioRepository(db *sqlx.DB) *ArquivoPDFEstagiarioRepository {
	return &ArquivoPDFEstagiarioRepository{db: db}
}

func (r *ArquivoPDFEstagiarioRepository) Create(ctx context.Context, a *models.ArquivoPDFEstagiario) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO arquivos_pdf_estagiario (estagiario_id, caminho_pdf) VALUES (?, ?)
	`, a.EstagiarioID, a.CaminhoPDF)
	if err != nil {
		return 0, fmt.Errorf("repository: registrar arquivo_pdf_estagiario: %w", err)
	}
	return res.LastInsertId()
}

// ArquivoZipRepository rastreia os lotes de frequência por setor/mês.
type ArquivoZipRepository struct{ db *sqlx.DB }

func NewArquivoZipRepository(db *sqlx.DB) *ArquivoZipRepository { return &ArquivoZipRepository{db: db} }

func (r *ArquivoZipRepository) Create(ctx context.Context, a *models.ArquivoZip) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO arquivos_zip (mes, ano, setor, tipo, nome, caminho_zip)
		VALUES (?, ?, ?, ?, ?, ?)
	`, a.Mes, a.Ano, a.Setor, a.Tipo, a.Nome, a.CaminhoZip)
	if err != nil {
		return 0, fmt.Errorf("repository: registrar arquivo_zip: %w", err)
	}
	return res.LastInsertId()
}

func (r *ArquivoZipRepository) FindByID(ctx context.Context, id int64) (*models.ArquivoZip, error) {
	var out models.ArquivoZip
	err := r.db.GetContext(ctx, &out, `
		SELECT id, mes, ano, setor, tipo, nome, caminho_zip, created_at FROM arquivos_zip WHERE id = ?
	`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar arquivo_zip: %w", err)
	}
	return &out, nil
}

// ArquivoZipFilter reúne os filtros opcionais de List.
type ArquivoZipFilter struct {
	Mes    string
	Ano    string
	Setor  string
	Limit  int
	Offset int
}

func (r *ArquivoZipRepository) List(ctx context.Context, f ArquivoZipFilter) ([]*models.ArquivoZip, int64, error) {
	where := "WHERE 1=1"
	args := []any{}
	if f.Mes != "" {
		where += " AND mes = ?"
		args = append(args, f.Mes)
	}
	if f.Ano != "" {
		where += " AND ano = ?"
		args = append(args, f.Ano)
	}
	if f.Setor != "" {
		where += " AND setor = ?"
		args = append(args, f.Setor)
	}

	var total int64
	if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM arquivos_zip "+where, args...); err != nil {
		return nil, 0, fmt.Errorf("repository: contar arquivos_zip: %w", err)
	}

	out := []*models.ArquivoZip{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	query := "SELECT id, mes, ano, setor, tipo, nome, caminho_zip, created_at FROM arquivos_zip " + where +
		" ORDER BY created_at DESC LIMIT ? OFFSET ?"
	if err := r.db.SelectContext(ctx, &out, query, append(args, f.Limit, f.Offset)...); err != nil {
		return nil, 0, fmt.Errorf("repository: listar arquivos_zip: %w", err)
	}
	return out, total, nil
}
