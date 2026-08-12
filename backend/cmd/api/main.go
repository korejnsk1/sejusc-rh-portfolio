// Command api é o ponto de entrada do backend do SEJUSC RH V4.
//
// Responsabilidades no boot, nesta ordem:
//  1. carregar e validar configuração (segredos JWT/criptografia);
//  2. conectar ao MySQL;
//  3. aplicar migrations pendentes (schema sempre atualizado ao subir);
//  4. montar repositórios/handlers/router;
//  5. subir o servidor HTTP com shutdown gracioso.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sejuscrh-v4/backend/internal/bootstrap"
	"sejuscrh-v4/backend/internal/config"
	"sejuscrh-v4/backend/internal/crypto"
	"sejuscrh-v4/backend/internal/database"
	"sejuscrh-v4/backend/internal/handlers"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/internal/server"
	"sejuscrh-v4/backend/migrations"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("aplicação encerrada com erro", "erro", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Connect(cfg)
	if err != nil {
		return err
	}
	defer db.Close()
	slog.Info("conectado ao MySQL", "host", cfg.DBHost, "database", cfg.DBName)

	if err := database.Migrate(cfg, migrations.FS); err != nil {
		return err
	}
	slog.Info("migrations aplicadas com sucesso")

	encryptor, err := crypto.NewEncryptor(cfg.FieldEncryptionKey)
	if err != nil {
		return err
	}

	usuarioRepo := repository.NewUsuarioRepository(db, encryptor, cfg.BlindIndexKey)
	funcionarioRepo := repository.NewFuncionarioRepository(db, encryptor, cfg.BlindIndexKey)

	if err := bootstrap.SeedInitialAdmin(context.Background(), usuarioRepo); err != nil {
		return err
	}

	deps := server.Dependencies{
		Config:      cfg,
		Health:      handlers.NewHealthHandler(db),
		Auth:        handlers.NewAuthHandler(usuarioRepo, cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL),
		Funcionario: handlers.NewFuncionarioHandler(funcionarioRepo),
	}
	router := server.NewRouter(deps)

	httpServer := server.New(":"+cfg.Port, router)

	go func() {
		slog.Info("servidor HTTP iniciado", "porta", cfg.Port, "ambiente", cfg.AppEnv)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("servidor HTTP encerrado inesperadamente", "erro", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("sinal de encerramento recebido, finalizando servidor HTTP...")
	server.Shutdown(httpServer, 10*time.Second)
	slog.Info("servidor encerrado")

	return nil
}
