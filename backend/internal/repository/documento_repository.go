package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// DocumentoRepository não lida com nenhum campo criptografado (ver
// comentário em models.Documento) — o conteúdo do arquivo em si nunca
// passa por aqui, só metadados.
type DocumentoRepository struct{ db *sqlx.DB }

func NewDocumentoRepository(db *sqlx.DB) *DocumentoRepository {
	return &DocumentoRepository{db: db}
}

const documentoColumns = `
	id, nome_original, nome_armazenado, caminho_arquivo, checksum_sha256,
	tamanho_bytes, tipo_documento, funcionario_id, estagiario_id, status,
	enviado_por, created_at
`

func (r *DocumentoRepository) Create(ctx context.Context, d *models.Documento) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO documentos (
			nome_original, nome_armazenado, caminho_arquivo, checksum_sha256,
			tamanho_bytes, tipo_documento, funcionario_id, estagiario_id, status, enviado_por
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		d.NomeOriginal, d.NomeArmazenado, d.CaminhoArquivo, d.ChecksumSHA256,
		d.TamanhoBytes, d.TipoDocumento, d.FuncionarioID, d.EstagiarioID, d.Status, d.EnviadoPor,
	)
	if err != nil {
		if errors.Is(mysqlDuplicateKey(err), ErrDuplicate) {
			return 0, ErrDuplicate
		}
		return 0, fmt.Errorf("repository: inserir documento: %w", err)
	}
	return res.LastInsertId()
}

func (r *DocumentoRepository) FindByID(ctx context.Context, id int64) (*models.Documento, error) {
	var out models.Documento
	err := r.db.GetContext(ctx, &out, `SELECT `+documentoColumns+` FROM documentos WHERE id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar documento: %w", err)
	}
	return &out, nil
}

// ListByFuncionario lista os documentos de um funcionário. Por padrão
// exclui os arquivados/removidos (mesma convenção de
// incluir_desligados em FuncionarioFilter) — incluirTodos=true traz tudo.
func (r *DocumentoRepository) ListByFuncionario(ctx context.Context, funcionarioID int64, incluirTodos bool) ([]*models.Documento, error) {
	return r.listByDono(ctx, "funcionario_id", funcionarioID, incluirTodos)
}

func (r *DocumentoRepository) ListByEstagiario(ctx context.Context, estagiarioID int64, incluirTodos bool) ([]*models.Documento, error) {
	return r.listByDono(ctx, "estagiario_id", estagiarioID, incluirTodos)
}

func (r *DocumentoRepository) listByDono(ctx context.Context, coluna string, donoID int64, incluirTodos bool) ([]*models.Documento, error) {
	where := coluna + " = ?"
	args := []any{donoID}
	if !incluirTodos {
		where += " AND status = ?"
		args = append(args, models.StatusDocumentoAtivo)
	}

	out := []*models.Documento{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	query := "SELECT " + documentoColumns + " FROM documentos WHERE " + where + " ORDER BY created_at DESC"
	if err := r.db.SelectContext(ctx, &out, query, args...); err != nil {
		return nil, fmt.Errorf("repository: listar documentos: %w", err)
	}
	return out, nil
}

// UpdateStatus muda o status de um documento (ativo/arquivado/removido —
// nunca apaga a linha nem o arquivo, ver models.Documento).
func (r *DocumentoRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE documentos SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return fmt.Errorf("repository: atualizar status do documento: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
