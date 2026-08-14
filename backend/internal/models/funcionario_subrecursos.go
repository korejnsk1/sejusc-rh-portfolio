package models

import "time"

// Beneficiario é um dependente de um funcionário (nenhum campo sensível
// o bastante pra justificar criptografia — nome de dependente e
// parentesco não entram na mesma categoria de CPF/dados bancários).
type Beneficiario struct {
	ID             int64     `json:"id" db:"id"`
	FuncionarioID  int64     `json:"funcionario_id" db:"funcionario_id"`
	Nome           string    `json:"nome" db:"nome"`
	Parentesco     *string   `json:"parentesco,omitempty" db:"parentesco"`
	DataNascimento *Date     `json:"data_nascimento,omitempty" db:"data_nascimento"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// FuncionarioFerias é um registro de período aquisitivo/de gozo de férias.
type FuncionarioFerias struct {
	ID                int64     `json:"id" db:"id"`
	FuncionarioID     int64     `json:"funcionario_id" db:"funcionario_id"`
	PeriodoAquisicao  *string   `json:"periodo_aquisicao,omitempty" db:"periodo_aquisicao"`
	PeriodoUtilizacao *string   `json:"periodo_utilizacao,omitempty" db:"periodo_utilizacao"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// FuncionarioTransferencia é um registro de mudança de lotação.
// DeLotacao/ParaLotacao são snapshots de texto (nome do setor no momento
// da transferência) — de propósito NÃO são FK: se um setor for renomeado
// depois, o histórico deve continuar mostrando o nome de quando a
// transferência aconteceu, não ser reescrito.
//
// ParaSetorID é só de ENTRADA (não persistido nesta tabela): o cliente
// manda o id do setor de destino, e o handler resolve o nome (pra
// ParaLotacao), busca o setor atual do funcionário (pra DeLotacao) e
// atualiza funcionarios.setor_id — tudo numa transação só (ver
// TransferenciaRepository.CriarERealocar). Sem isso, registrar uma
// transferência não mudava o setor atual do funcionário (bug real
// encontrado e corrigido).
type FuncionarioTransferencia struct {
	ID                int64     `json:"id" db:"id"`
	FuncionarioID     int64     `json:"funcionario_id" db:"funcionario_id"`
	DataTransferencia *Date     `json:"data_transferencia,omitempty" db:"data_transferencia"`
	DeLotacao         *string   `json:"de_lotacao,omitempty" db:"de_lotacao"`
	ParaLotacao       *string   `json:"para_lotacao,omitempty" db:"para_lotacao"`
	ParaSetorID       *int64    `json:"para_setor_id,omitempty" db:"-"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}
