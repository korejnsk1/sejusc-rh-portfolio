// Package testsupport dá a repository e server (e a qualquer outro
// pacote que precise) uma forma compartilhada de rodar testes de
// integração contra um MySQL de teste de verdade — nunca o banco de
// desenvolvimento/produção, sempre uma instância/URL separada (ver
// scripts/test.sh e TEST_DB_* abaixo).
//
// Só é importado por arquivos `_test.go` em todo o resto do módulo —
// nunca aparece no binário de produção (cmd/api não importa isto, direta
// ou indiretamente).
package testsupport

import (
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/config"
	"sejuscrh-v4/backend/internal/crypto"
	"sejuscrh-v4/backend/internal/database"
	"sejuscrh-v4/backend/migrations"
)

var (
	once     sync.Once
	sharedDB *sqlx.DB
	setupErr error
)

// DBConfig monta a config do banco de teste a partir de TEST_DB_HOST/
// PORT/USER/PASSWORD/NAME (com defaults sensatos pro container efêmero
// que scripts/test.sh sobe).
func DBConfig() *config.Config {
	return &config.Config{
		DBHost:     os.Getenv("TEST_DB_HOST"),
		DBPort:     envOr("TEST_DB_PORT", "3306"),
		DBUser:     envOr("TEST_DB_USER", "root"),
		DBPassword: envOr("TEST_DB_PASSWORD", "testroot"),
		DBName:     envOr("TEST_DB_NAME", "sejuscrh_v4_test"),
	}
}

// DB devolve a conexão de teste compartilhada por todo o processo de
// teste — conecta e aplica as migrations só na primeira chamada
// (`sync.Once`), não importa qual pacote/teste chega primeiro. Pula o
// teste (t.Skip) se TEST_DB_HOST não estiver definido: são testes de
// integração, não devem quebrar um `go test ./...` sem infraestrutura de
// teste disponível.
func DB(t *testing.T) *sqlx.DB {
	t.Helper()
	if os.Getenv("TEST_DB_HOST") == "" {
		t.Skip("TEST_DB_HOST não definido — pulando teste de integração (ver scripts/test.sh)")
	}
	once.Do(func() {
		cfg := DBConfig()
		db, err := sqlx.Connect("mysql", cfg.MySQLDSN())
		if err != nil {
			setupErr = fmt.Errorf("conectando no banco de teste: %w", err)
			return
		}
		if err := database.Migrate(cfg, migrations.FS); err != nil {
			setupErr = fmt.Errorf("aplicando migrations no banco de teste: %w", err)
			return
		}
		sharedDB = db
	})
	if setupErr != nil {
		t.Fatalf("testsupport: %v", setupErr)
	}
	return sharedDB
}

// Reset limpa todas as tabelas de domínio — chame no início de cada teste
// que precisa de estado limpo (a maioria). Também registra uma limpeza
// no final via t.Cleanup, por garantia (não deveria fazer diferença já
// que o próximo Reset limpa de novo antes de começar, mas deixa o banco
// de teste limpo pra quem for inspecionar manualmente entre execuções).
func Reset(t *testing.T, db *sqlx.DB) {
	t.Helper()
	if err := truncateAll(db); err != nil {
		t.Fatalf("testsupport: limpando banco de teste: %v", err)
	}
	t.Cleanup(func() { _ = truncateAll(db) })
}

func truncateAll(db *sqlx.DB) error {
	tabelas := []string{
		"audit_logs", "arquivos_pdf", "arquivos_pdf_estagiario", "arquivos_zip", "documentos",
		"document_templates", "beneficiarios", "funcionario_ferias",
		"funcionario_transferencias", "feriados_municipais",
		"estagiarios", "funcionarios", "usuarios", "setores",
	}
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS=0"); err != nil {
		return err
	}
	defer db.Exec("SET FOREIGN_KEY_CHECKS=1")
	for _, tabela := range tabelas {
		if _, err := db.Exec("TRUNCATE TABLE " + tabela); err != nil {
			return fmt.Errorf("truncando %s: %w", tabela, err)
		}
	}
	return nil
}

// FieldKey/BlindKey são chaves fixas (não aleatórias) só pra tornar os
// testes reprodutíveis — nunca usadas fora de `go test`.
func FieldKey() []byte { return key(10) }
func BlindKey() []byte { return key(20) }

// JWTSecret assina tokens de teste — mesmo tamanho mínimo exigido em
// produção (ver config.Load), só pra bater com qualquer validação que
// algum dia venha a checar o tamanho do próprio []byte também em teste.
func JWTSecret() []byte {
	return []byte("chave-jwt-fixa-de-teste-nao-usar-em-producao!!!")
}

// Encryptor monta um crypto.Encryptor pronto com FieldKey().
func Encryptor(t *testing.T) *crypto.Encryptor {
	t.Helper()
	enc, err := crypto.NewEncryptor(FieldKey())
	if err != nil {
		t.Fatalf("testsupport: criando encryptor de teste: %v", err)
	}
	return enc
}

func key(seed byte) []byte {
	k := make([]byte, 32)
	for i := range k {
		k[i] = seed + byte(i)
	}
	return k
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
