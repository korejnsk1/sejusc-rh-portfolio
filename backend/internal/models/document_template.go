package models

import "time"

// DocumentTemplate é um modelo de documento (.docx) com placeholders
// {{campo}} — usado por internal/doctemplate pra gerar declarações,
// atestados e ofícios a partir dos dados de um funcionário/estagiário.
// `Conteudo` é o .docx original em bytes (LONGBLOB — ver
// migrations/000001_init_schema, tabela já existia desde o início, sem
// nada usando até agora); `Tipo` é só um rótulo livre pra organizar na
// tela de gestão (ex.: "declaracao", "atestado", "oficio"), sem
// validação de valores fechados no backend — a lista de opções vive no
// frontend.
type DocumentTemplate struct {
	ID        int64     `json:"id" db:"id"`
	Nome      string    `json:"nome" db:"nome"`
	Tipo      *string   `json:"tipo,omitempty" db:"tipo"`
	Conteudo  []byte    `json:"-" db:"conteudo"` // nunca serializa no JSON — só sai pelo endpoint de download/geração
	CriadoPor *int64    `json:"criado_por,omitempty" db:"criado_por"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
