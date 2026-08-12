package models

import "time"

// Funcionario é a representação já decriptografada de um servidor
// (efetivo ou comissionado), usada dentro da aplicação. Ver FuncionarioRow
// para o espelho da tabela (com colunas *_enc) usado apenas dentro do
// repository.
type Funcionario struct {
	ID                BigID      `json:"id"`
	Nome              string     `json:"nome"`
	Matricula         *string    `json:"matricula,omitempty"`
	Vinculo           *string    `json:"vinculo,omitempty"`
	Cargo             *string    `json:"cargo,omitempty"`
	Funcao            *string    `json:"funcao,omitempty"`
	SecretariaLotacao *string    `json:"secretaria_lotacao,omitempty"`
	Status            string     `json:"status"`

	CPF                  string  `json:"cpf,omitempty"`
	RG                   string  `json:"rg,omitempty"`
	OrgaoEmissor         string  `json:"orgao_emissor,omitempty"`
	PIS                  string  `json:"pis,omitempty"`
	TituloEleitor        string  `json:"titulo_eleitor,omitempty"`
	Endereco             string  `json:"endereco,omitempty"`
	Telefone             string  `json:"telefone,omitempty"`
	ContatoEmergencia    string  `json:"contato_emergencia,omitempty"`
	NomePai              string  `json:"nome_pai,omitempty"`
	NomeMae              string  `json:"nome_mae,omitempty"`
	VencimentoSalario    string  `json:"vencimento_salario,omitempty"`

	DataNascimento *time.Time `json:"data_nascimento,omitempty"`
	Sexo           *string    `json:"sexo,omitempty"`
	EstadoCivil    *string    `json:"estado_civil,omitempty"`

	DataAdmissao *time.Time `json:"data_admissao,omitempty"`
	CadastradoPor *int64    `json:"cadastrado_por,omitempty"`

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
	ID                int64   `db:"id"`
	Nome              string  `db:"nome"`
	Matricula         *string `db:"matricula"`
	Vinculo           *string `db:"vinculo"`
	Cargo             *string `db:"cargo"`
	Funcao            *string `db:"funcao"`
	SecretariaLotacao *string `db:"secretaria_lotacao"`
	Status            string  `db:"status"`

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

	DataNascimento *time.Time `db:"data_nascimento"`
	Sexo           *string    `db:"sexo"`
	EstadoCivil    *string    `db:"estado_civil"`

	DataAdmissao  *time.Time `db:"data_admissao"`
	CadastradoPor *int64     `db:"cadastrado_por"`

	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}
