package models

import "time"

// Configuracao é a linha única (id=1) de configurações globais do sistema
// — ver migration 000005_configuracoes. Leitura livre (qualquer papel
// autenticado — o Dashboard precisa ler PainelBIURL), escrita só admin
// (ver router.go).
type Configuracao struct {
	ID          int64     `json:"id" db:"id"`
	PainelBIURL string    `json:"painel_bi_url" db:"painel_bi_url"`
	UpdatedPor  *int64    `json:"updated_por,omitempty" db:"updated_por"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}
