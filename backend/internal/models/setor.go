package models

import "time"

// Setor é um setor/lotação da secretaria (ex.: "SEAI", "SECID/PAC
// Alvorada") — antes um VARCHAR livre repetido em funcionarios e
// estagiarios (sujeito a grafias divergentes tipo "SEAI" vs "S.E.A.I"),
// agora uma entidade própria referenciada por FK
// (funcionarios.setor_id/estagiarios.setor_id). Nenhum campo sensível.
//
// Sem soft-delete (deleted_at) nem rota de exclusão — mesmo padrão de
// Usuario: "apagar" um setor é só desativá-lo (Ativo=false). A FK em
// funcionarios/estagiarios usa ON DELETE RESTRICT (padrão implícito do
// MySQL), então um DELETE físico é impossível a nível de banco enquanto
// alguém referenciar o setor.
type Setor struct {
	ID   int64  `json:"id" db:"id"`
	Nome string `json:"nome" db:"nome"`
	// SetorPaiID é a hierarquia organizacional (migrations/000007_ficha_funcional)
	// — motivado pelo campo "EXECUTIVA/PASTA" da Ficha Funcional, que é a
	// divisão de TOPO da cadeia de um setor (ex.: GTI ⊂ DEADM ⊂ SECEX —
	// SECEX é a Executiva/Pasta). nil = setor de topo (sem pai). Ver
	// SetorRepository.ResolverExecutivaPasta.
	SetorPaiID *int64    `json:"setor_pai_id,omitempty" db:"setor_pai_id"`
	Ativo      bool      `json:"ativo" db:"ativo"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}
