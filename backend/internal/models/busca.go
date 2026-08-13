package models

// ResultadoBusca é um item unificado de busca — funcionário OU
// estagiário, discriminado por Tipo. Deliberadamente NÃO inclui CPF nem
// qualquer outro campo criptografado: alimenta uma paleta de comando de
// busca rápida (CommandPalette.jsx), não uma tela de cadastro completo —
// para o registro inteiro, o frontend já tem
// GET /api/funcionarios/{id} / GET /api/estagiarios/{id}.
type ResultadoBusca struct {
	Tipo              string  `json:"tipo" db:"tipo"` // "funcionario" ou "estagiario"
	ID                int64   `json:"id" db:"id"`
	Nome              string  `json:"nome" db:"nome"`
	Matricula         *string `json:"matricula,omitempty" db:"matricula"`
	Cargo             *string `json:"cargo,omitempty" db:"cargo"`
	SecretariaLotacao *string `json:"secretaria_lotacao,omitempty" db:"secretaria_lotacao"`
	Status            string  `json:"status" db:"status"`
}
