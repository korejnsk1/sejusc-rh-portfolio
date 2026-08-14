// Comando seedadmin garante que existe um usuário administrador utilizável,
// criado a partir das variáveis SEED_ADMIN_NOME/MATRICULA/PASSWORD/CPF do
// .env — as mesmas que internal/bootstrap.SeedInitialAdmin já usa.
//
// Diferença: o bootstrap automático só roda quando a tabela `usuarios`
// está inteiramente vazia (primeira subida). Depois que o banco já tem
// outros usuários (ex.: após uma importação do V3), o bootstrap vira
// no-op — se o admin original for perdido (linha apagada por engano,
// truncate, etc.), não existe mais um jeito automático de recriá-lo.
// Este comando cobre esse buraco: roda a qualquer momento, olhando só
// pela MATRICULA de SEED_ADMIN_MATRICULA, não pelo tamanho da tabela.
//
// Idempotente: se já existe um usuário com essa matrícula, não faz nada
// — a menos que --reset-senha seja passado, que troca só a senha (e força
// primeiro_acesso=1) do usuário existente, sem mexer no resto.
//
// Não roda como parte da aplicação; é uma ferramenta de operação, como
// cmd/importv3. Nunca imprime a senha nem o CPF de SEED_ADMIN_* — quem
// precisa desses valores já os definiu no .env.
package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"sejuscrh-v4/backend/internal/config"
	"sejuscrh-v4/backend/internal/crypto"
	"sejuscrh-v4/backend/internal/validate"
)

func main() {
	resetSenha := flag.Bool("reset-senha", false, "se o usuário já existir, atualiza a senha (a partir de SEED_ADMIN_PASSWORD) e força troca no próximo login")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("seedadmin: config inválida: %v", err)
	}

	nome := os.Getenv("SEED_ADMIN_NOME")
	matricula := os.Getenv("SEED_ADMIN_MATRICULA")
	senha := os.Getenv("SEED_ADMIN_PASSWORD")
	cpf := os.Getenv("SEED_ADMIN_CPF")
	if nome == "" || matricula == "" || senha == "" || cpf == "" {
		log.Fatal("seedadmin: SEED_ADMIN_NOME/SEED_ADMIN_MATRICULA/SEED_ADMIN_PASSWORD/SEED_ADMIN_CPF precisam estar definidos no .env")
	}
	if !validate.CPF(cpf) {
		log.Fatal("seedadmin: SEED_ADMIN_CPF inválido — corrija o .env")
	}

	db, err := sqlx.Connect("mysql", cfg.MySQLDSN())
	if err != nil {
		log.Fatalf("seedadmin: falha ao conectar no banco: %v", err)
	}
	defer db.Close()

	enc, err := crypto.NewEncryptor(cfg.FieldEncryptionKey)
	if err != nil {
		log.Fatalf("seedadmin: %v", err)
	}

	var existingID int64
	err = db.Get(&existingID, "SELECT id FROM usuarios WHERE matricula = ? AND deleted_at IS NULL", matricula)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("seedadmin: gerando hash da senha: %v", err)
		}
		cpfEnc, err := enc.Encrypt(cpf)
		if err != nil {
			log.Fatalf("seedadmin: criptografando cpf: %v", err)
		}
		cpfHash := crypto.BlindIndex(cfg.BlindIndexKey, cpf)

		_, err = db.Exec(`
			INSERT INTO usuarios
				(nome, matricula, password_hash, role, cpf_enc, cpf_hash, primeiro_acesso, ativo)
			VALUES (?, ?, ?, 'admin', ?, ?, 1, 1)`,
			nome, matricula, string(hash), cpfEnc, cpfHash)
		if err != nil {
			log.Fatalf("seedadmin: inserindo admin: %v", err)
		}
		fmt.Println("seedadmin: usuário admin criado com sucesso (matrícula de SEED_ADMIN_MATRICULA). Faça login com o CPF de SEED_ADMIN_CPF e a senha de SEED_ADMIN_PASSWORD — primeiro acesso vai pedir troca de senha.")

	case err == nil:
		if !*resetSenha {
			fmt.Printf("seedadmin: já existe um usuário com essa matrícula (id=%d) — nada a fazer. Use --reset-senha para trocar a senha dele.\n", existingID)
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("seedadmin: gerando hash da senha: %v", err)
		}
		if _, err := db.Exec(`UPDATE usuarios SET password_hash = ?, primeiro_acesso = 1, role = 'admin', ativo = 1 WHERE id = ?`, string(hash), existingID); err != nil {
			log.Fatalf("seedadmin: atualizando senha: %v", err)
		}
		fmt.Printf("seedadmin: senha do usuário id=%d resetada para o valor de SEED_ADMIN_PASSWORD — primeiro acesso vai pedir troca.\n", existingID)

	default:
		log.Fatalf("seedadmin: checando usuário existente: %v", err)
	}
}
