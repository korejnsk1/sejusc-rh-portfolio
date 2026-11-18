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

// FuncionarioFerias é um registro de período aquisitivo/de gozo de férias
// OU de licença maternidade (ver Tipo) — mesma mecânica prática (marca os
// dias na folha de frequência), só muda o rótulo mostrado. DataInicio/
// DataFim (opcionais) são as datas de verdade do período — usadas pra
// marcar os dias na folha (ver frequencia.MontarDiasDoMesComFerias);
// PeriodoAquisicao/PeriodoUtilizacao continuam sendo texto livre, pro
// registro histórico do RH (só fazem sentido pra férias).
type FuncionarioFerias struct {
	ID                int64     `json:"id" db:"id"`
	FuncionarioID     int64     `json:"funcionario_id" db:"funcionario_id"`
	PeriodoAquisicao  *string   `json:"periodo_aquisicao,omitempty" db:"periodo_aquisicao"`
	PeriodoUtilizacao *string   `json:"periodo_utilizacao,omitempty" db:"periodo_utilizacao"`
	DataInicio        *Date     `json:"data_inicio,omitempty" db:"data_inicio"`
	DataFim           *Date     `json:"data_fim,omitempty" db:"data_fim"`
	// Tipo: "ferias" ou "licenca_maternidade" (ver migrations/000010).
	Tipo      string    `json:"tipo" db:"tipo"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// TipoFeriasValido checa o campo Tipo de FuncionarioFerias/EstagiarioFerias
// contra a mesma lista fechada do ENUM da coluna (migrations/000010 e
// 000011) — evita gravar um valor que o banco aceitaria só por coincidência
// de tipo (string vazia cairia no DEFAULT 'ferias' do banco, mascarando um
// valor nunca preenchido; aqui tratamos vazio como "ferias" explicitamente
// antes de chamar isto, ver handlers).
func TipoFeriasValido(tipo string) bool {
	switch tipo {
	case "ferias", "licenca_maternidade", "licenca_paternidade", "licenca_medica", "licenca_especial":
		return true
	default:
		return false
	}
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
