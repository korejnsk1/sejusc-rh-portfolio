package models

import "time"

// Estagiario é a representação já decriptografada de um estagiário, usada
// dentro da aplicação. Ver EstagiarioRow para o espelho da tabela (colunas
// *_enc) usado só dentro do repository.
type Estagiario struct {
	ID    BigID   `json:"id"`
	Nome  string  `json:"nome"`
	Cargo *string `json:"cargo,omitempty"`

	// Ver o comentário equivalente em Funcionario: SetorID é o campo de
	// escrita, SecretariaLotacao é só leitura (JOIN no repository).
	SetorID           *int64  `json:"setor_id,omitempty"`
	SecretariaLotacao *string `json:"secretaria_lotacao,omitempty"`
	Curso             *string `json:"curso,omitempty"`
	PeriodoAno        *string `json:"periodo_ano,omitempty"`
	TurnoModalidade   *string `json:"turno_modalidade,omitempty"`
	Status            string  `json:"status"`

	RA                   string  `json:"ra,omitempty"`
	CPF                  string  `json:"cpf,omitempty"`
	NomeEmergencia       string  `json:"nome_emergencia,omitempty"`
	ParentescoEmergencia *string `json:"parentesco_emergencia,omitempty"`
	ContatoEmergencia    string  `json:"contato_emergencia,omitempty"`
	Banco                string  `json:"banco,omitempty"`
	Agencia              string  `json:"agencia,omitempty"`
	ContaCorrente        string  `json:"conta_corrente,omitempty"`
	ValorBolsa           string  `json:"valor_bolsa,omitempty"`
	AuxilioTransporte    string  `json:"auxilio_transporte,omitempty"`

	EtniaRaca       *string `json:"etnia_raca,omitempty"`
	TipoSanguineo   *string `json:"tipo_sanguineo,omitempty"`
	EstadoCivil     *string `json:"estado_civil,omitempty"`
	PCD             bool    `json:"pcd"`
	TipoDeficiencia *string `json:"tipo_deficiencia,omitempty"`
	LaudoMedico     bool    `json:"laudo_medico"`

	DataInicioCurso   *Date `json:"data_inicio_curso,omitempty"`
	DataFimCurso      *Date `json:"data_fim_curso,omitempty"`
	InicioContrato    *Date `json:"inicio_contrato,omitempty"`
	FinalContrato     *Date `json:"final_contrato,omitempty"`
	DataInicioEstagio *Date `json:"data_inicio_estagio,omitempty"`
	DataFimEstagio    *Date `json:"data_fim_estagio,omitempty"`

	// Horario/HorarioEntrada/HorarioSaida/RecessoInicio/RecessoFinal
	// existem na migration desde o início mas nunca tinham sido mapeados
	// pro Go — mesmo achado já feito uma vez para Funcionario (ver
	// BACKLOG.md item 6): a folha de frequência de estagiário precisa
	// deles pro cabeçalho e pra marcar "RECESSO" na grade de dias.
	Horario        *string `json:"horario,omitempty"`
	HorarioEntrada *string `json:"horario_entrada,omitempty"`
	HorarioSaida   *string `json:"horario_saida,omitempty"`
	RecessoInicio  *Date   `json:"recesso_inicio,omitempty"`
	RecessoFinal   *Date   `json:"recesso_final,omitempty"`

	CadastradoPor *int64    `json:"cadastrado_por,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// EstagiarioRow espelha a tabela `estagiarios`.
type EstagiarioRow struct {
	ID    int64   `db:"id"`
	Nome  string  `db:"nome"`
	Cargo *string `db:"cargo"`

	SetorID         *int64  `db:"setor_id"`
	SetorNome       *string `db:"setor_nome"`
	Curso           *string `db:"curso"`
	PeriodoAno      *string `db:"periodo_ano"`
	TurnoModalidade *string `db:"turno_modalidade"`
	Status          string  `db:"status"`

	RAEnc                *string `db:"ra_enc"`
	CPFEnc               *string `db:"cpf_enc"`
	CPFHash              *string `db:"cpf_hash"`
	NomeEmergenciaEnc    *string `db:"nome_emergencia_enc"`
	ParentescoEmergencia *string `db:"parentesco_emergencia"`
	ContatoEmergenciaEnc *string `db:"contato_emergencia_enc"`
	BancoEnc             *string `db:"banco_enc"`
	AgenciaEnc           *string `db:"agencia_enc"`
	ContaCorrenteEnc     *string `db:"conta_corrente_enc"`
	ValorBolsaEnc        *string `db:"valor_bolsa_enc"`
	AuxilioTransporteEnc *string `db:"auxilio_transporte_enc"`

	EtniaRaca       *string `db:"etnia_raca"`
	TipoSanguineo   *string `db:"tipo_sanguineo"`
	EstadoCivil     *string `db:"estado_civil"`
	PCD             bool    `db:"pcd"`
	TipoDeficiencia *string `db:"tipo_deficiencia"`
	LaudoMedico     bool    `db:"laudo_medico"`

	DataInicioCurso   *Date `db:"data_inicio_curso"`
	DataFimCurso      *Date `db:"data_fim_curso"`
	InicioContrato    *Date `db:"inicio_contrato"`
	FinalContrato     *Date `db:"final_contrato"`
	DataInicioEstagio *Date `db:"data_inicio_estagio"`
	DataFimEstagio    *Date `db:"data_fim_estagio"`

	Horario        *string `db:"horario"`
	HorarioEntrada *string `db:"horario_entrada"`
	HorarioSaida   *string `db:"horario_saida"`
	RecessoInicio  *Date   `db:"recesso_inicio"`
	RecessoFinal   *Date   `db:"recesso_final"`

	CadastradoPor *int64     `db:"cadastrado_por"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
	DeletedAt     *time.Time `db:"deleted_at"`
}
