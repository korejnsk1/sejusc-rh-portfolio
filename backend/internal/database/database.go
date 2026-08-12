// Package database gerencia a conexão com o MySQL e a aplicação de
// migrations versionadas em backend/migrations.
package database

import (
	"database/sql"
	"embed"
	"fmt"
	"log/slog"
	"time"

	"github.com/golang-migrate/migrate/v4"
	mysqlmigrate "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jmoiron/sqlx"

	_ "github.com/go-sql-driver/mysql"

	"sejuscrh-v4/backend/internal/config"
)

// Connect abre o pool de conexões com o MySQL e valida com um Ping,
// tentando algumas vezes — no docker-compose o container do backend
// costuma subir antes do MySQL terminar de inicializar.
func Connect(cfg *config.Config) (*sqlx.DB, error) {
	db, err := sqlx.Connect("mysql", cfg.MySQLDSN())
	if err != nil {
		return nil, fmt.Errorf("database: falha ao abrir conexão: %w", err)
	}

	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

	var pingErr error
	for attempt := 1; attempt <= 10; attempt++ {
		if pingErr = db.Ping(); pingErr == nil {
			return db, nil
		}
		slog.Warn("database: aguardando MySQL ficar disponível", "tentativa", attempt, "erro", pingErr)
		time.Sleep(time.Duration(attempt) * time.Second)
	}
	return nil, fmt.Errorf("database: MySQL indisponível após múltiplas tentativas: %w", pingErr)
}

// Migrate aplica todas as migrations pendentes em migrationsFS até a versão
// mais recente. É chamado automaticamente no boot do backend (ver
// cmd/api/main.go) para que `docker compose up` sempre suba com o schema
// atualizado, sem passo manual.
//
// Usa uma conexão própria, separada do pool passado para os repositórios,
// com `multiStatements=true` — necessário porque os arquivos de migration
// têm vários `CREATE TABLE` num único arquivo. Essa flag NÃO é habilitada
// na conexão usada pelo resto da aplicação (cfg.MySQLDSN, em config.go):
// como toda query do dia a dia é parametrizada, não há necessidade de
// múltiplos statements por Exec ali, e deixar a flag desligada por padrão
// remove uma superfície de stacked-queries caso algum código futuro monte
// SQL por concatenação por engano.
func Migrate(cfg *config.Config, migrationsFS embed.FS) error {
	migrationDB, err := sql.Open("mysql", cfg.MySQLDSN()+"&multiStatements=true")
	if err != nil {
		return fmt.Errorf("database: falha ao abrir conexão de migration: %w", err)
	}
	defer migrationDB.Close()

	driver, err := mysqlmigrate.WithInstance(migrationDB, &mysqlmigrate.Config{})
	if err != nil {
		return fmt.Errorf("database: falha ao iniciar driver de migration: %w", err)
	}

	source, err := iofs.New(migrationsFS, ".")
	if err != nil {
		return fmt.Errorf("database: falha ao abrir migrations embutidas: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, "mysql", driver)
	if err != nil {
		return fmt.Errorf("database: falha ao criar migrator: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("database: falha ao aplicar migrations: %w", err)
	}
	return nil
}
