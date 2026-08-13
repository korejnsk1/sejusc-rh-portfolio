package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/crypto"
	"sejuscrh-v4/backend/internal/models"
)

var (
	ErrNotFound = errors.New("repository: registro não encontrado")
	// ErrDuplicate indica violação de UNIQUE (matrícula ou CPF já
	// cadastrados) — handlers traduzem isso para HTTP 409, nunca 500.
	ErrDuplicate = errors.New("repository: registro duplicado")
)

// mysqlDuplicateKey converte o erro 1062 (Duplicate entry) do MySQL em
// ErrDuplicate; qualquer outro erro passa adiante sem modificação.
func mysqlDuplicateKey(err error) error {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return ErrDuplicate
	}
	return err
}

// UsuarioRepository concentra todo o acesso à tabela `usuarios`. É o único
// lugar do sistema que lê/escreve o CPF em texto claro — imediatamente
// criptografado antes do INSERT/UPDATE e decriptografado só depois de ler
// do banco, nunca exposto além desta camada.
type UsuarioRepository struct {
	db  *sqlx.DB
	enc *crypto.Encryptor
	// blindIndexKey assina o índice cego do CPF (busca/unicidade sem
	// decriptografar em massa). Ver crypto.BlindIndex.
	blindIndexKey []byte
}

func NewUsuarioRepository(db *sqlx.DB, enc *crypto.Encryptor, blindIndexKey []byte) *UsuarioRepository {
	return &UsuarioRepository{db: db, enc: enc, blindIndexKey: blindIndexKey}
}

func (r *UsuarioRepository) FindByMatricula(ctx context.Context, matricula string) (*models.Usuario, error) {
	var row models.UsuarioRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, nome, matricula, password_hash, role, cargo, cpf_enc, cpf_hash,
		       primeiro_acesso, termo_aceito, data_termo_aceito, ultimo_login_em, sessoes_revogadas_em,
		       ativo, created_at, updated_at
		FROM usuarios
		WHERE matricula = ? AND deleted_at IS NULL
	`, matricula)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar usuario por matricula: %w", err)
	}
	return r.decrypt(row)
}

// FindByCPF localiza um usuário pelo CPF — usado no login, já que a tela
// (ver frontend/src/pages/Login.jsx) autentica por CPF, não por matrícula.
// Assim como FuncionarioRepository.FindByCPF, busca pelo blind index
// (cpf_hash) sem nunca decriptografar a coluna em massa.
func (r *UsuarioRepository) FindByCPF(ctx context.Context, cpf string) (*models.Usuario, error) {
	hash := crypto.BlindIndex(r.blindIndexKey, cpf)
	var row models.UsuarioRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, nome, matricula, password_hash, role, cargo, cpf_enc, cpf_hash,
		       primeiro_acesso, termo_aceito, data_termo_aceito, ultimo_login_em, sessoes_revogadas_em,
		       ativo, created_at, updated_at
		FROM usuarios
		WHERE cpf_hash = ? AND deleted_at IS NULL
	`, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar usuario por cpf: %w", err)
	}
	return r.decrypt(row)
}

func (r *UsuarioRepository) FindByID(ctx context.Context, id int64) (*models.Usuario, error) {
	var row models.UsuarioRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, nome, matricula, password_hash, role, cargo, cpf_enc, cpf_hash,
		       primeiro_acesso, termo_aceito, data_termo_aceito, ultimo_login_em, sessoes_revogadas_em,
		       ativo, created_at, updated_at
		FROM usuarios
		WHERE id = ? AND deleted_at IS NULL
	`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar usuario por id: %w", err)
	}
	return r.decrypt(row)
}

// Create insere um novo usuário. u.PasswordHash já deve conter o hash
// bcrypt (gerado no service/handler de auth, nunca aqui) e u.CPF o valor em
// texto claro, que será criptografado antes de tocar o banco.
func (r *UsuarioRepository) Create(ctx context.Context, u *models.Usuario) (int64, error) {
	cpfEnc, err := r.enc.Encrypt(u.CPF)
	if err != nil {
		return 0, fmt.Errorf("repository: criptografar cpf: %w", err)
	}
	cpfHash := crypto.BlindIndex(r.blindIndexKey, u.CPF)

	res, err := r.db.ExecContext(ctx, `
		INSERT INTO usuarios (nome, matricula, password_hash, role, cargo, cpf_enc, cpf_hash, primeiro_acesso)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, u.Nome, u.Matricula, u.PasswordHash, u.Role, u.Cargo, nullableStr(cpfEnc), nullableStr(cpfHash), u.PrimeiroAcesso)
	if err != nil {
		if dup := mysqlDuplicateKey(err); errors.Is(dup, ErrDuplicate) {
			return 0, ErrDuplicate
		}
		return 0, fmt.Errorf("repository: inserir usuario: %w", err)
	}
	return res.LastInsertId()
}

// List retorna todos os usuários (para a tela de gestão de contas, só
// `admin`). roleFilter/ativoFilter são opcionais (nil = sem filtro).
func (r *UsuarioRepository) List(ctx context.Context, roleFilter *models.Role, ativoFilter *bool) ([]*models.Usuario, error) {
	query := `
		SELECT id, nome, matricula, password_hash, role, cargo, cpf_enc, cpf_hash,
		       primeiro_acesso, termo_aceito, data_termo_aceito, ultimo_login_em, sessoes_revogadas_em,
		       ativo, created_at, updated_at
		FROM usuarios
		WHERE deleted_at IS NULL
	`
	args := []any{}
	if roleFilter != nil {
		query += " AND role = ?"
		args = append(args, *roleFilter)
	}
	if ativoFilter != nil {
		query += " AND ativo = ?"
		args = append(args, *ativoFilter)
	}
	query += " ORDER BY nome"

	var rows []models.UsuarioRow
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, fmt.Errorf("repository: listar usuarios: %w", err)
	}

	out := make([]*models.Usuario, 0, len(rows))
	for _, row := range rows {
		u, err := r.decrypt(row)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}

// Update altera os campos editáveis de uma conta pelo admin: nome,
// cargo, papel e status ativo/inativo — substituição completa desses
// quatro campos (mesmo padrão de PUT usado em funcionários/estagiários).
// Chamava-se UpdateRoleStatus quando só cobria papel/status; passou a
// incluir nome/cargo. Nunca toca CPF nem senha, que têm fluxos próprios
// (CPF é imutável após a criação da conta; senha só via
// ChangePassword/ResetPassword, nunca por aqui).
func (r *UsuarioRepository) Update(ctx context.Context, id int64, nome string, cargo *string, role models.Role, ativo bool) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE usuarios SET nome = ?, cargo = ?, role = ?, ativo = ? WHERE id = ? AND deleted_at IS NULL
	`, nome, cargo, role, ativo, id)
	if err != nil {
		return fmt.Errorf("repository: atualizar usuario: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdatePassword troca o password_hash de um usuário. primeiroAcesso
// define se a próxima sessão deve forçar troca de senha novamente — true
// quando é um reset feito pelo admin (o usuário recebe uma senha
// temporária e precisa trocá-la), false quando é o próprio usuário
// trocando a senha via ChangePassword.
func (r *UsuarioRepository) UpdatePassword(ctx context.Context, id int64, passwordHash string, primeiroAcesso bool) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE usuarios SET password_hash = ?, primeiro_acesso = ? WHERE id = ? AND deleted_at IS NULL
	`, passwordHash, primeiroAcesso, id)
	if err != nil {
		return fmt.Errorf("repository: atualizar senha do usuario: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Logout revoga todas as sessões (refresh tokens) do usuário a partir de
// agora — ver comentário da coluna em
// migrations/000003_usuarios_logout.up.sql e AuthHandler.Refresh, que é
// quem de fato recusa o token depois disso. O access token em uso
// continua válido até expirar sozinho (até 15min) — só a capacidade de
// renová-lo é cortada; revogar o access token também exigiria checar
// isso em toda requisição autenticada, não só no refresh, custo maior
// pra um sistema que já tem TTL de access token curto.
func (r *UsuarioRepository) Logout(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE usuarios SET sessoes_revogadas_em = NOW() WHERE id = ? AND deleted_at IS NULL
	`, id)
	if err != nil {
		return fmt.Errorf("repository: revogar sessões do usuario: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// AcceptTerm marca o termo de uso como aceito pelo próprio usuário
// (termo_aceito=true, data_termo_aceito=agora) — colunas que já existiam
// no schema desde o início, mas sem endpoint nenhum as preenchendo.
func (r *UsuarioRepository) AcceptTerm(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE usuarios SET termo_aceito = TRUE, data_termo_aceito = NOW() WHERE id = ? AND deleted_at IS NULL
	`, id)
	if err != nil {
		return fmt.Errorf("repository: aceitar termo de uso: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// CountActiveAdmins conta quantos usuários ativos têm role=admin — usado
// para impedir que o último admin do sistema seja rebaixado ou desativado
// (o que trancaria a gestão de contas para sempre, sem acesso ao banco).
func (r *UsuarioRepository) CountActiveAdmins(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM usuarios WHERE role = ? AND ativo = TRUE AND deleted_at IS NULL
	`, models.RoleAdmin)
	if err != nil {
		return 0, fmt.Errorf("repository: contar admins ativos: %w", err)
	}
	return count, nil
}

// Count retorna quantos usuários existem (usado só para decidir se o
// admin inicial precisa ser semeado no boot — ver cmd/api/main.go).
func (r *UsuarioRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM usuarios`); err != nil {
		return 0, fmt.Errorf("repository: contar usuarios: %w", err)
	}
	return count, nil
}

func (r *UsuarioRepository) decrypt(row models.UsuarioRow) (*models.Usuario, error) {
	cpf, err := r.enc.Decrypt(deref(row.CPFEnc))
	if err != nil {
		return nil, fmt.Errorf("repository: decriptografar cpf do usuario %d: %w", row.ID, err)
	}
	return &models.Usuario{
		ID:                 row.ID,
		Nome:               row.Nome,
		Matricula:          row.Matricula,
		PasswordHash:       row.PasswordHash,
		Role:               row.Role,
		Cargo:              row.Cargo,
		CPF:                cpf,
		PrimeiroAcesso:     row.PrimeiroAcesso,
		TermoAceito:        row.TermoAceito,
		DataTermoAceito:    row.DataTermoAceito,
		UltimoLoginEm:      row.UltimoLoginEm,
		SessoesRevogadasEm: row.SessoesRevogadasEm,
		Ativo:              row.Ativo,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func nullableStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}
