package models

import "time"

// EstagiarioFerias é um período de férias OU de licença maternidade (ver
// Tipo) de um estagiário — mesmo papel de FuncionarioFerias, mas sem os
// campos de texto livre legados: esta tabela nasce só com datas de verdade
// (ver migrations/000009 e 000010).
type EstagiarioFerias struct {
	ID           int64  `json:"id" db:"id"`
	EstagiarioID int64  `json:"estagiario_id" db:"estagiario_id"`
	DataInicio   *Date  `json:"data_inicio,omitempty" db:"data_inicio"`
	DataFim      *Date  `json:"data_fim,omitempty" db:"data_fim"`
	// Tipo: "ferias" ou "licenca_maternidade" (ver migrations/000010).
	Tipo      string    `json:"tipo" db:"tipo"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
