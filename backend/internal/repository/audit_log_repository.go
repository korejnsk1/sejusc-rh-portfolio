package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/models"
)

// AuditLogRepository grava e consulta a trilha de auditoria. Não faz
// criptografia nenhuma — ver internal/audit.Logger para a política de o
// que pode/não pode ser gravado aqui (nunca campo sensível de
// funcionário/estagiário/usuário).
type AuditLogRepository struct{ db *sqlx.DB }

func NewAuditLogRepository(db *sqlx.DB) *AuditLogRepository { return &AuditLogRepository{db: db} }

func (r *AuditLogRepository) Create(ctx context.Context, log *models.AuditLog) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO audit_logs (usuario_id, acao, entidade, entidade_id, mensagem, dados_anteriores, dados_novos, ip_address, user_agent)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, log.UsuarioID, log.Acao, log.Entidade, log.EntidadeID, log.Mensagem, log.DadosAnteriores, log.DadosNovos, log.IPAddress, log.UserAgent)
	if err != nil {
		return fmt.Errorf("repository: inserir audit_log: %w", err)
	}
	return nil
}

// AuditLogFilter reúne os filtros opcionais de List.
type AuditLogFilter struct {
	UsuarioID  *int64
	Entidade   string
	EntidadeID *int64
	Acao       string
	De         *time.Time // created_at >= De
	Ate        *time.Time // created_at <= Ate
	Limit      int
	Offset     int
}

// List retorna uma página de registros de auditoria (mais recentes
// primeiro) e o total que casa com o filtro. Faz LEFT JOIN com usuarios só
// pra trazer o nome de quem fez a ação — nunca decriptografa nada (nome
// não é campo criptografado).
func (r *AuditLogRepository) List(ctx context.Context, f AuditLogFilter) ([]*models.AuditLog, int64, error) {
	where := "WHERE 1=1"
	args := []any{}

	if f.UsuarioID != nil {
		where += " AND al.usuario_id = ?"
		args = append(args, *f.UsuarioID)
	}
	if f.Entidade != "" {
		where += " AND al.entidade = ?"
		args = append(args, f.Entidade)
	}
	if f.EntidadeID != nil {
		where += " AND al.entidade_id = ?"
		args = append(args, *f.EntidadeID)
	}
	if f.Acao != "" {
		where += " AND al.acao = ?"
		args = append(args, f.Acao)
	}
	if f.De != nil {
		where += " AND al.created_at >= ?"
		args = append(args, *f.De)
	}
	if f.Ate != nil {
		where += " AND al.created_at <= ?"
		args = append(args, *f.Ate)
	}

	var total int64
	if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM audit_logs al "+where, args...); err != nil {
		return nil, 0, fmt.Errorf("repository: contar audit_logs: %w", err)
	}

	out := []*models.AuditLog{} // não nil: lista vazia deve virar "[]" no JSON, nunca "null"
	query := `
		SELECT al.id, al.usuario_id, u.nome AS usuario_nome, al.acao, al.entidade, al.entidade_id,
		       al.mensagem, al.dados_anteriores, al.dados_novos, al.ip_address, al.user_agent, al.created_at
		FROM audit_logs al
		LEFT JOIN usuarios u ON u.id = al.usuario_id
	` + where + " ORDER BY al.created_at DESC LIMIT ? OFFSET ?"
	if err := r.db.SelectContext(ctx, &out, query, append(args, f.Limit, f.Offset)...); err != nil {
		return nil, 0, fmt.Errorf("repository: listar audit_logs: %w", err)
	}
	return out, total, nil
}
