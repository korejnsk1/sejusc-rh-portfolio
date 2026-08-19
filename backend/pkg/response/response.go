// Package response padroniza as respostas JSON da API.
package response

// testee
import (
	"encoding/json"
	"log/slog"
	"net/http"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type Envelope struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(Envelope{Data: data}); err != nil {
		slog.Error("response: falha ao codificar JSON", "erro", err)
	}
}

func Error(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{Error: message})
}

// ServerError responde 500 e, ao contrário de Error, também loga a causa
// raiz (com request_id, correlacionável ao log de acesso do
// RequestLogger). Existe porque um "erro ao processar X" genérico sem
// nada no log é praticamente impossível de depurar em produção — use isto
// sempre que o 500 vier de um erro inesperado (banco, criptografia etc.),
// nunca para erros de validação (esses usam Error normal, com 4xx).
func ServerError(w http.ResponseWriter, r *http.Request, err error, message string) {
	slog.Error("erro interno",
		"erro", err,
		"method", r.Method,
		"path", r.URL.Path,
		"request_id", chimiddleware.GetReqID(r.Context()),
	)
	Error(w, http.StatusInternalServerError, message)
}
