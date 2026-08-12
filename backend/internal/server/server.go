package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

// New cria um *http.Server já configurado com timeouts sensatos —
// evita que uma conexão pendurada segure o processo indefinidamente.
func New(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

// Shutdown encerra o servidor graciosamente, dando até `timeout` para
// requisições em andamento terminarem antes de forçar o encerramento.
func Shutdown(srv *http.Server, timeout time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server: erro durante shutdown gracioso", "erro", err)
	}
}
