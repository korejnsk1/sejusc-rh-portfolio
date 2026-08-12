package models

import "time"

// AuditLog é uma linha da trilha de auditoria — quem fez o quê, em qual
// registro, de onde. Ver internal/audit.Logger pra como isso é escrito, e
// o comentário em internal/audit/audit.go pra por que `DadosNovos` nunca
// carrega campos sensíveis de funcionários/estagiários/usuários.
type AuditLog struct {
	ID              int64      `json:"id" db:"id"`
	UsuarioID       *int64     `json:"usuario_id,omitempty" db:"usuario_id"`
	UsuarioNome     *string    `json:"usuario_nome,omitempty" db:"usuario_nome"` // via JOIN, só leitura
	Acao            string     `json:"acao" db:"acao"`
	Entidade        string     `json:"entidade" db:"entidade"`
	EntidadeID      *int64     `json:"entidade_id,omitempty" db:"entidade_id"`
	Mensagem        *string    `json:"mensagem,omitempty" db:"mensagem"`
	DadosAnteriores *string    `json:"dados_anteriores,omitempty" db:"dados_anteriores"` // JSON cru (texto), sem struct sensível
	DadosNovos      *string    `json:"dados_novos,omitempty" db:"dados_novos"`
	IPAddress       *string    `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent       *string    `json:"user_agent,omitempty" db:"user_agent"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
}
