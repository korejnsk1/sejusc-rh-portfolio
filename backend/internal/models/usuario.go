package models

import "time"

// Role define o nível de acesso de um usuário do sistema.
type Role string

const (
	RoleAdmin  Role = "admin"
	RoleEditor Role = "editor"
	RoleViewer Role = "viewer"
)

// Usuario representa uma conta de acesso já decriptografada — é o que
// trafega dentro da aplicação (handlers, serviços). A senha nunca aparece
// aqui como texto claro: só existe PasswordHash (bcrypt) e, na
// autenticação, a senha recebida do cliente é comparada diretamente contra
// o hash, sem nunca ser persistida.
type Usuario struct {
	ID              int64      `json:"id" db:"id"`
	Nome            string     `json:"nome" db:"nome"`
	Matricula       string     `json:"matricula" db:"matricula"`
	PasswordHash    string     `json:"-" db:"password_hash"`
	Role            Role       `json:"role" db:"role"`
	Cargo           *string    `json:"cargo,omitempty" db:"cargo"`
	CPF             string     `json:"cpf,omitempty" db:"-"` // decriptografado em runtime; nunca lido/escrito direto no banco
	PrimeiroAcesso  bool       `json:"primeiro_acesso" db:"primeiro_acesso"`
	TermoAceito     bool       `json:"termo_aceito" db:"termo_aceito"`
	DataTermoAceito *time.Time `json:"data_termo_aceito,omitempty" db:"data_termo_aceito"`
	UltimoLoginEm   *time.Time `json:"ultimo_login_em,omitempty" db:"ultimo_login_em"`
	Ativo           bool       `json:"ativo" db:"ativo"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

// usuarioRow espelha exatamente as colunas da tabela `usuarios`, incluindo
// as versões criptografadas (`cpf_enc`/`cpf_hash`) que nunca devem vazar
// para fora da camada de repositório.
type UsuarioRow struct {
	ID              int64      `db:"id"`
	Nome            string     `db:"nome"`
	Matricula       string     `db:"matricula"`
	PasswordHash    string     `db:"password_hash"`
	Role            Role       `db:"role"`
	Cargo           *string    `db:"cargo"`
	CPFEnc          *string    `db:"cpf_enc"`
	CPFHash         *string    `db:"cpf_hash"`
	PrimeiroAcesso  bool       `db:"primeiro_acesso"`
	TermoAceito     bool       `db:"termo_aceito"`
	DataTermoAceito *time.Time `db:"data_termo_aceito"`
	UltimoLoginEm   *time.Time `db:"ultimo_login_em"`
	Ativo           bool       `db:"ativo"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
}
