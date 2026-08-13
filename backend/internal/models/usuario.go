package models

import "time"

// Role define o nível de acesso de um usuário do sistema. Os três papéis
// de negócio (não são níveis genéricos de CRUD):
//
//   - RoleAdmin:      superusuário — edita e vê tudo, e é o único papel que
//     pode gerenciar contas de outros usuários (criar, desativar, trocar
//     papel). Ver middleware.RequireRole nas rotas /usuarios.
//   - RoleRH:         edita e vê todos os dados de RH (funcionários,
//     estagiários, documentos, férias, transferências), mas não gerencia
//     contas de usuários — só o admin faz isso.
//   - RoleSecretaria: vê tudo, mas somente leitura. Nunca deve passar em
//     middleware.RequireRole de uma rota de escrita (POST/PUT/DELETE).
type Role string

const (
	RoleAdmin      Role = "admin"
	RoleRH         Role = "rh"
	RoleSecretaria Role = "secretaria"
)

// CanWrite indica se o papel tem permissão de criar/editar/excluir dados de
// RH (funcionários, estagiários, documentos etc.). Usado nos handlers para
// decidir quais rotas de escrita aceitam o papel — ver
// internal/middleware.RequireRole.
func (r Role) CanWrite() bool {
	return r == RoleAdmin || r == RoleRH
}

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
	// SessoesRevogadasEm: qualquer refresh token emitido ANTES deste
	// instante é rejeitado — é como o logout funciona sem precisar de uma
	// tabela de sessões (ver AuthHandler.Logout/Refresh). Nunca exposto
	// no JSON: é só controle interno, o frontend não precisa disso.
	SessoesRevogadasEm *time.Time `json:"-" db:"sessoes_revogadas_em"`
	Ativo              bool       `json:"ativo" db:"ativo"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at" db:"updated_at"`
}

// usuarioRow espelha exatamente as colunas da tabela `usuarios`, incluindo
// as versões criptografadas (`cpf_enc`/`cpf_hash`) que nunca devem vazar
// para fora da camada de repositório.
type UsuarioRow struct {
	ID                 int64      `db:"id"`
	Nome               string     `db:"nome"`
	Matricula          string     `db:"matricula"`
	PasswordHash       string     `db:"password_hash"`
	Role               Role       `db:"role"`
	Cargo              *string    `db:"cargo"`
	CPFEnc             *string    `db:"cpf_enc"`
	CPFHash            *string    `db:"cpf_hash"`
	PrimeiroAcesso     bool       `db:"primeiro_acesso"`
	TermoAceito        bool       `db:"termo_aceito"`
	DataTermoAceito    *time.Time `db:"data_termo_aceito"`
	UltimoLoginEm      *time.Time `db:"ultimo_login_em"`
	SessoesRevogadasEm *time.Time `db:"sessoes_revogadas_em"`
	Ativo              bool       `db:"ativo"`
	CreatedAt          time.Time  `db:"created_at"`
	UpdatedAt          time.Time  `db:"updated_at"`
}
