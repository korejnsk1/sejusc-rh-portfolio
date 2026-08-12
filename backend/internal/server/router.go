// Package server monta o router HTTP (chi) e liga rotas aos handlers.
package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"sejuscrh-v4/backend/internal/config"
	"sejuscrh-v4/backend/internal/handlers"
	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/models"
)

// Dependencies agrupa tudo que o router precisa para registrar as rotas.
type Dependencies struct {
	Config      *config.Config
	Health      *handlers.HealthHandler
	Auth        *handlers.AuthHandler
	Funcionario *handlers.FuncionarioHandler
}

func NewRouter(d Dependencies) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30 * time.Second))
	r.Use(appmiddleware.RequestLogger)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   d.Config.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", d.Health.Check)

		r.Post("/auth/login", d.Auth.Login)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.Auth(d.Config.JWTSecret))

			r.Get("/auth/me", d.Auth.Me)

			r.Route("/funcionarios", func(r chi.Router) {
				// Leitura: qualquer papel autenticado, inclusive
				// "secretaria" (somente leitura em todo o sistema).
				r.Get("/", d.Funcionario.List)
				r.Get("/{id}", d.Funcionario.Get)

				// Escrita: só admin e rh (ver models.Role.CanWrite).
				r.Group(func(r chi.Router) {
					r.Use(appmiddleware.RequireRole(string(models.RoleAdmin), string(models.RoleRH)))
					r.Post("/", d.Funcionario.Create)
				})
			})
		})
	})

	return r
}
