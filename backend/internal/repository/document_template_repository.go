package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// DocumentTemplateRepository não lida com nenhum campo criptografado —
// o .docx guardado é um MODELO (sem dado de ninguém ainda, só
// placeholders), não um documento preenchido.
type DocumentTemplateRepository struct{ db *sqlx.DB }

func NewDocumentTemplateRepository(db *sqlx.DB) *DocumentTemplateRepository {
	return &DocumentTemplateRepository{db: db}
}

// Create grava o template (nome, tipo, conteúdo binário do .docx) e
// devolve o id gerado.
func (r *DocumentTemplateRepository) Create(ctx context.Context, t *models.DocumentTemplate) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO document_templates (nome, tipo, conteudo, criado_por) VALUES (?, ?, ?, ?)`,
		t.Nome, t.Tipo, t.Conteudo, t.CriadoPor,
	)
	if err != nil {
		return 0, fmt.Errorf("repository: inserir template de documento: %w", err)
	}
	return res.LastInsertId()
}

// List devolve todos os templates SEM o campo `conteudo` (o .docx em si
// pode ter alguns MB — não faz sentido carregar isso pra uma tela de
// listagem; ver FindByID pra buscar com conteúdo, usado na geração).
func (r *DocumentTemplateRepository) List(ctx context.Context) ([]*models.DocumentTemplate, error) {
	out := []*models.DocumentTemplate{} // não nil: lista vazia vira "[]" no JSON, nunca "null"
	err := r.db.SelectContext(ctx, &out,
		`SELECT id, nome, tipo, criado_por, created_at, updated_at FROM document_templates ORDER BY nome`,
	)
	if err != nil {
		return nil, fmt.Errorf("repository: listar templates de documento: %w", err)
	}
	return out, nil
}

// FindByID busca um template COM o conteúdo do .docx — usado tanto pra
// baixar o template original quanto pra gerar um documento a partir dele.
func (r *DocumentTemplateRepository) FindByID(ctx context.Context, id int64) (*models.DocumentTemplate, error) {
	var t models.DocumentTemplate
	err := r.db.GetContext(ctx, &t,
		`SELECT id, nome, tipo, conteudo, criado_por, created_at, updated_at FROM document_templates WHERE id = ?`,
		id,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar template de documento por id: %w", err)
	}
	return &t, nil
}

// Delete remove o template — sem soft-delete de propósito, ao contrário
// de setores/usuários: um template não é referenciado por FK nenhuma
// (documentos GERADOS a partir dele não guardam vínculo, só o resultado
// já baixado), então não existe "quem já está usando" pra proteger.
func (r *DocumentTemplateRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM document_templates WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("repository: excluir template de documento: %w", err)
	}
	linhas, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("repository: confirmar exclusão de template de documento: %w", err)
	}
	if linhas == 0 {
		return ErrNotFound
	}
	return nil
}
