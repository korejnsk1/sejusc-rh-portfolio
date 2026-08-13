// Package bootstrap contém rotinas de inicialização únicas (idempotentes)
// executadas no boot do backend, além das migrations de schema.
package bootstrap

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"

	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/internal/validate"
)

// SeedInitialAdmin cria o primeiro usuário administrador se, e somente se,
// a tabela `usuarios` estiver vazia e as variáveis SEED_ADMIN_* estiverem
// definidas. Sem isso, um ambiente novo (`docker compose up` pela primeira
// vez) não teria como logar — não existe seed hardcoded no código nem
// senha padrão fixa: a senha do admin inicial só existe se o operador a
// definir explicitamente no .env.
func SeedInitialAdmin(ctx context.Context, repo *repository.UsuarioRepository) error {
	count, err := repo.Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil // já existe pelo menos um usuário; nada a fazer
	}

	matricula := os.Getenv("SEED_ADMIN_MATRICULA")
	senha := os.Getenv("SEED_ADMIN_PASSWORD")
	nome := os.Getenv("SEED_ADMIN_NOME")
	cpf := os.Getenv("SEED_ADMIN_CPF")
	
	if matricula == "" || senha == "" || nome == "" || cpf == "" {
		return nil // sem dados de seed; deixa o banco sem usuários (setup manual)
	}
	// CPF é a credencial de login (ver AuthHandler.Login) — sem um CPF
	// válido, o admin semeado ficaria criado mas ninguém conseguiria
	// entrar com ele. Falha alto em vez de criar uma conta inacessível.
	if !validate.CPF(cpf) {
		return fmt.Errorf("bootstrap: SEED_ADMIN_CPF inválido — corrija o .env antes de subir o backend")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("bootstrap: gerar hash da senha do admin inicial: %w", err)
	}

	admin := &models.Usuario{
		Nome:           nome,
		Matricula:      matricula,
		PasswordHash:   string(hash),
		Role:           models.RoleAdmin,
		CPF:            cpf,
		PrimeiroAcesso: true,
	}
	if _, err := repo.Create(ctx, admin); err != nil {
		return fmt.Errorf("bootstrap: criar admin inicial: %w", err)
	}
	return nil
}
