package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/crypto"
	"sejuscrh-v4/backend/internal/models"
)

var ErrNotFound = errors.New("repository: registro não encontrado")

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
		       primeiro_acesso, termo_aceito, data_termo_aceito, ultimo_login_em,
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

func (r *UsuarioRepository) FindByID(ctx context.Context, id int64) (*models.Usuario, error) {
	var row models.UsuarioRow
	err := r.db.GetContext(ctx, &row, `
		SELECT id, nome, matricula, password_hash, role, cargo, cpf_enc, cpf_hash,
		       primeiro_acesso, termo_aceito, data_termo_aceito, ultimo_login_em,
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
		return 0, fmt.Errorf("repository: inserir usuario: %w", err)
	}
	return res.LastInsertId()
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
		ID:              row.ID,
		Nome:            row.Nome,
		Matricula:       row.Matricula,
		PasswordHash:    row.PasswordHash,
		Role:            row.Role,
		Cargo:           row.Cargo,
		CPF:             cpf,
		PrimeiroAcesso:  row.PrimeiroAcesso,
		TermoAceito:     row.TermoAceito,
		DataTermoAceito: row.DataTermoAceito,
		UltimoLoginEm:   row.UltimoLoginEm,
		Ativo:           row.Ativo,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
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
