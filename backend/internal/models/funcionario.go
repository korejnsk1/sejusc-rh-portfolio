package models

import "time"

// Funcionario é a representação já decriptografada de um servidor
// (efetivo ou comissionado), usada dentro da aplicação. Ver FuncionarioRow
// para o espelho da tabela (com colunas *_enc) usado apenas dentro do
// repository.
type Funcionario struct {
	ID        BigID   `json:"id"`
	Nome      string  `json:"nome"`
	Matricula *string `json:"matricula,omitempty"`
	Vinculo   *string `json:"vinculo,omitempty"`
	Cargo     *string `json:"cargo,omitempty"`
	Funcao    *string `json:"funcao,omitempty"`

	// SetorID é o campo de ESCRITA (POST/PUT) — referencia setores.id.
	// SecretariaLotacao é só de LEITURA: nome do setor resolvido via JOIN
	// no repository, nunca uma coluna própria de funcionarios (ver
	// migrations/000004_setores). Mantido no JSON pra não quebrar telas
	// que só exibem (lista/busca/detalhe) — só formulários de
	// criar/editar precisam trocar pra usar setor_id.
	SetorID           *int64  `json:"setor_id,omitempty"`
	SecretariaLotacao *string `json:"secretaria_lotacao,omitempty"`
	Status            string  `json:"status"`

	// Jornada — usados na folha de frequência (ver internal/frequencia).
	// HorarioEntrada/HorarioSaida vêm de colunas TIME; o driver MySQL
	// devolve TIME como string ("08:00:00"), não time.Time (só
	// DATE/DATETIME/TIMESTAMP são convertidos com parseTime=true) — por
	// isso são *string aqui, não *Date.
	HorarioEntrada *string `json:"horario_entrada,omitempty"`
	HorarioSaida   *string `json:"horario_saida,omitempty"`
	CargaHoraria   *string `json:"carga_horaria,omitempty"`

	CPF               string `json:"cpf,omitempty"`
	RG                string `json:"rg,omitempty"`
	OrgaoEmissor      string `json:"orgao_emissor,omitempty"`
	PIS               string `json:"pis,omitempty"`
	TituloEleitor     string `json:"titulo_eleitor,omitempty"`
	Endereco          string `json:"endereco,omitempty"`
	Telefone          string `json:"telefone,omitempty"`
	ContatoEmergencia string `json:"contato_emergencia,omitempty"`
	NomePai           string `json:"nome_pai,omitempty"`
	NomeMae           string `json:"nome_mae,omitempty"`
	VencimentoSalario string `json:"vencimento_salario,omitempty"`

	DataNascimento *Date   `json:"data_nascimento,omitempty"`
	Sexo           *string `json:"sexo,omitempty"`
	EstadoCivil    *string `json:"estado_civil,omitempty"`

	DataAdmissao  *Date  `json:"data_admissao,omitempty"`
	CadastradoPor *int64 `json:"cadastrado_por,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BigID existe apenas para deixar explícito, no JSON, que IDs são
// unsigned de 64 bits — evita surpresas de overflow em clients JS
// (Number em JS só é seguro até 2^53). O frontend trata este campo como
// string quando precisa de precisão total; para os volumes deste sistema
// (milhares de registros) usar number é seguro na prática.
type BigID = int64

// FuncionarioRow espelha a tabela `funcionarios`: os campos sensíveis
// aparecem apenas como *_enc (ciphertext) — a decriptografia acontece
// exclusivamente dentro do repository, nunca em handlers/services.
type FuncionarioRow struct {
	ID        int64   `db:"id"`
	Nome      string  `db:"nome"`
	Matricula *string `db:"matricula"`
	Vinculo   *string `db:"vinculo"`
	Cargo     *string `db:"cargo"`
	Funcao    *string `db:"funcao"`

	// SetorID é a coluna de verdade; SetorNome só existe quando o SELECT
	// faz JOIN setores (ver funcionarioColumns) — populado como
	// `s.nome AS setor_nome`.
	SetorID   *int64  `db:"setor_id"`
	SetorNome *string `db:"setor_nome"`
	Status    string  `db:"status"`

	HorarioEntrada *string `db:"horario_entrada"`
	HorarioSaida   *string `db:"horario_saida"`
	CargaHoraria   *string `db:"carga_horaria"`

	CPFEnc               *string `db:"cpf_enc"`
	CPFHash              *string `db:"cpf_hash"`
	RGEnc                *string `db:"rg_enc"`
	OrgaoEmissorEnc      *string `db:"orgao_emissor_enc"`
	PISEnc               *string `db:"pis_enc"`
	TituloEleitorEnc     *string `db:"titulo_eleitor_enc"`
	EnderecoEnc          *string `db:"endereco_enc"`
	TelefoneEnc          *string `db:"telefone_enc"`
	ContatoEmergenciaEnc *string `db:"contato_emergencia_enc"`
	NomePaiEnc           *string `db:"nome_pai_enc"`
	NomeMaeEnc           *string `db:"nome_mae_enc"`
	VencimentoSalarioEnc *string `db:"vencimento_salario_enc"`

	DataNascimento *Date   `db:"data_nascimento"`
	Sexo           *string `db:"sexo"`
	EstadoCivil    *string `db:"estado_civil"`

	DataAdmissao  *Date  `db:"data_admissao"`
	CadastradoPor *int64 `db:"cadastrado_por"`

	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}
