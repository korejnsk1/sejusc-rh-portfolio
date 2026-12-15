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
	Config           *config.Config
	Health           *handlers.HealthHandler
	Auth             *handlers.AuthHandler
	Usuario          *handlers.UsuarioHandler
	Funcionario      *handlers.FuncionarioHandler
	FuncionarioSub   *handlers.FuncionarioSubrecursosHandler
	Estagiario       *handlers.EstagiarioHandler
	AuditLog         *handlers.AuditLogHandler
	Feriado          *handlers.FeriadoHandler
	Setor            *handlers.SetorHandler
	Frequencia       *handlers.FrequenciaHandler
	Dashboard        *handlers.DashboardHandler
	Documento        *handlers.DocumentoHandler
	DocumentTemplate *handlers.DocumentTemplateHandler
	Busca            *handlers.BuscaHandler
	Configuracao     *handlers.ConfiguracaoHandler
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
	// Registrado depois do CORS de propósito: CORS precisa envolver TUDO
	// (inclusive uma resposta 429 bloqueada aqui), senão o frontend nem
	// consegue ler o corpo do erro — o navegador barra a resposta por
	// falta de cabeçalho CORS antes mesmo do JS tocar nela.
	r.Use(appmiddleware.NewRateLimiter(d.Config.RateLimitRequestsPerMinute, d.Config.RateLimitBurst).Middleware)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", d.Health.Check)

		r.Post("/auth/login", d.Auth.Login)
		// Refresh não usa Auth (o access token pode já ter expirado): a
		// validação é do próprio refresh token, dentro do handler.
		r.Post("/auth/refresh", d.Auth.Refresh)

		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.Auth(d.Config.JWTSecret))

			r.Get("/auth/me", d.Auth.Me)
			r.Put("/auth/senha", d.Auth.ChangePassword)
			r.Post("/auth/logout", d.Auth.Logout)
			r.Post("/auth/aceitar-termo", d.Auth.AceitarTermo)

			// Métricas da tela inicial: leitura livre, nenhum campo
			// sensível (ver models.DashboardMetricas).
			r.Get("/dashboard/metricas", d.Dashboard.Metricas)

			// Busca unificada (CommandPalette.jsx): leitura livre, nenhum
			// campo sensível (ver models.ResultadoBusca).
			r.Get("/busca", d.Busca.Buscar)

			// Configurações globais (hoje só a URL do painel Power BI):
			// leitura livre — todo mundo que abre o Dashboard precisa ler
			// isso —, escrita só admin (mesma tela /administracao/configuracoes
			// já restrita a admin no frontend).
			r.Route("/configuracoes", func(r chi.Router) {
				r.Get("/", d.Configuracao.Get)
				r.Group(func(r chi.Router) {
					r.Use(appmiddleware.RequireRole(string(models.RoleAdmin)))
					r.Put("/painel-bi", d.Configuracao.UpdatePainelBI)
				})
			})

			r.Route("/funcionarios", func(r chi.Router) {
				// Leitura: qualquer papel autenticado, inclusive
				// "secretaria" (somente leitura em todo o sistema) —
				// inclui os sub-recursos (beneficiários/férias/transferências).
				r.Get("/", d.Funcionario.List)
				r.Get("/{id}", d.Funcionario.Get)
				r.Get("/{id}/beneficiarios", d.FuncionarioSub.ListBeneficiarios)
				r.Get("/{id}/ferias", d.FuncionarioSub.ListFerias)
				r.Get("/{id}/transferencias", d.FuncionarioSub.ListTransferencias)
				r.Get("/{id}/frequencia", d.Frequencia.DownloadPDF)
				r.Get("/{id}/documentos", d.Documento.ListPorFuncionario)

				// Escrita: só admin e rh (ver models.Role.CanWrite).
				r.Group(func(r chi.Router) {
					r.Use(appmiddleware.RequireRole(string(models.RoleAdmin), string(models.RoleRH)))
					r.Post("/", d.Funcionario.Create)
					r.Put("/{id}", d.Funcionario.Update)
					r.Delete("/{id}", d.Funcionario.Delete)
					r.Post("/{id}/restaurar", d.Funcionario.Restore)

					r.Post("/{id}/beneficiarios", d.FuncionarioSub.CreateBeneficiario)
					r.Delete("/{id}/beneficiarios/{beneficiarioID}", d.FuncionarioSub.DeleteBeneficiario)
					r.Post("/{id}/ferias", d.FuncionarioSub.CreateFerias)
					r.Delete("/{id}/ferias/{feriasID}", d.FuncionarioSub.DeleteFerias)
					r.Post("/{id}/transferencias", d.FuncionarioSub.CreateTransferencia)
					r.Delete("/{id}/transferencias/{transferenciaID}", d.FuncionarioSub.DeleteTransferencia)

					r.Post("/{id}/frequencia/gerar", d.Frequencia.GerarPDF)
				})
			})

			r.Route("/estagiarios", func(r chi.Router) {
				// Mesma política de acesso de /funcionarios.
				r.Get("/", d.Estagiario.List)
				r.Get("/{id}", d.Estagiario.Get)
				r.Get("/{id}/documentos", d.Documento.ListPorEstagiario)
				r.Get("/{id}/frequencia", d.Frequencia.DownloadPDFEstagiario)
				r.Get("/{id}/ferias", d.Estagiario.ListFerias)

				r.Group(func(r chi.Router) {
					r.Use(appmiddleware.RequireRole(string(models.RoleAdmin), string(models.RoleRH)))
					r.Post("/", d.Estagiario.Create)
					r.Put("/{id}", d.Estagiario.Update)
					r.Delete("/{id}", d.Estagiario.Delete)
					r.Post("/{id}/restaurar", d.Estagiario.Restore)

					r.Post("/{id}/frequencia/gerar", d.Frequencia.GerarPDFEstagiario)
					r.Post("/{id}/ferias", d.Estagiario.CreateFerias)
					r.Delete("/{id}/ferias/{feriasID}", d.Estagiario.DeleteFerias)
				})
			})

			// Gestão de contas: só admin (ver models.Role, doc no topo).
			r.Route("/usuarios", func(r chi.Router) {
				r.Use(appmiddleware.RequireRole(string(models.RoleAdmin)))
				r.Get("/", d.Usuario.List)
				r.Post("/", d.Usuario.Create)
				r.Put("/{id}", d.Usuario.Update)
				r.Post("/{id}/resetar-senha", d.Usuario.ResetPassword)
			})

			// Auditoria: só admin — quem fez o quê, de onde (ver
			// internal/audit para a política de dados sensíveis).
			r.Group(func(r chi.Router) {
				r.Use(appmiddleware.RequireRole(string(models.RoleAdmin)))
				r.Get("/audit-logs", d.AuditLog.List)
			})

			// Feriados: leitura livre (usado pelo calendário e por baixo
			// dos panos no cálculo de dias úteis), escrita só admin/rh.
			r.Route("/feriados", func(r chi.Router) {
				r.Get("/", d.Feriado.List)
				r.Group(func(r chi.Router) {
					r.Use(appmiddleware.RequireRole(string(models.RoleAdmin), string(models.RoleRH)))
					r.Post("/", d.Feriado.Create)
					r.Delete("/{id}", d.Feriado.Delete)
				})
			})

			// Setores: leitura livre (usado nos formulários de
			// funcionário/estagiário e na tela de gestão de setores),
			// escrita só admin/rh — mesmo padrão de /feriados. Sem rota de
			// DELETE (ver SetorHandler.Update): desativar é a forma de
			// "remover" um setor sem quebrar a FK de quem já está nele.
			r.Route("/setores", func(r chi.Router) {
				r.Get("/", d.Setor.List)
				r.Group(func(r chi.Router) {
					r.Use(appmiddleware.RequireRole(string(models.RoleAdmin), string(models.RoleRH)))
					r.Post("/", d.Setor.Create)
					r.Put("/{id}", d.Setor.Update)
				})
			})

			// Documentos anexados a funcionário/estagiário: download é
			// leitura livre (mesmo padrão do resto da API); upload/
			// arquivar/reativar/excluir só admin/rh. Listagem fica
			// pendurada em /funcionarios/{id}/documentos e
			// /estagiarios/{id}/documentos, acima.
			r.Route("/documentos", func(r chi.Router) {
				r.Get("/{id}", d.Documento.Download)
				r.Group(func(r chi.Router) {
					r.Use(appmiddleware.RequireRole(string(models.RoleAdmin), string(models.RoleRH)))
					r.Post("/", d.Documento.Upload)
					r.Put("/{id}/arquivar", d.Documento.Arquivar)
					r.Put("/{id}/reativar", d.Documento.Reativar)
					r.Delete("/{id}", d.Documento.Delete)
				})
			})

			// Templates de documento (declaração/atestado/ofício, .docx
			// com placeholders {{campo}} — ver internal/doctemplate):
			// listar é leitura livre, upload/exclusão só admin/rh. Gerar
			// um documento a partir de um template também é leitura
			// livre — não persiste nada, só lê dado que um usuário
			// autenticado qualquer já pode ler via GET
			// /funcionarios/{id} ou /estagiarios/{id} (CPF incluso,
			// mesmo nível de exposição). Já o LOTE é só admin/rh, como o de
			// frequência: é exportação em massa de dados pessoais.
			r.Route("/document-templates", func(r chi.Router) {
				r.Get("/", d.DocumentTemplate.List)
				r.Get("/{id}/gerar", d.DocumentTemplate.Gerar)
				r.Group(func(r chi.Router) {
					r.Use(appmiddleware.RequireRole(string(models.RoleAdmin), string(models.RoleRH)))
					r.Post("/", d.DocumentTemplate.Upload)
					r.Delete("/{id}", d.DocumentTemplate.Delete)
					r.Post("/{id}/gerar-lote", d.DocumentTemplate.GerarLote)
				})
			})

			// Lotes de frequência por setor (ZIP) — leitura livre,
			// geração só admin/rh. Download individual fica em
			// /funcionarios/{id}/frequencia e /estagiarios/{id}/frequencia
			// acima. Lote de funcionário e de estagiário compartilham a
			// mesma listagem/download (distinguíveis pelo campo `tipo`,
			// "frequencia" vs "frequencia_estagiario") — só a GERAÇÃO tem
			// rota própria, porque lê de tabelas diferentes.
			r.Route("/frequencia/zip", func(r chi.Router) {
				r.Get("/", d.Frequencia.ListZip)
				r.Get("/{id}", d.Frequencia.DownloadZip)
				r.Group(func(r chi.Router) {
					r.Use(appmiddleware.RequireRole(string(models.RoleAdmin), string(models.RoleRH)))
					r.Post("/", d.Frequencia.GerarZip)
					r.Post("/estagiarios", d.Frequencia.GerarZipEstagiario)
				})
			})
		})
	})

	return r
}
