package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"sejuscrh-v4/backend/pkg/response"
)

// RateLimiter é um limitador de taxa em memória, por IP de origem — token
// bucket simples, sem dependência nova (mesmo espírito de
// internal/frequencia calcular feriados à mão em vez de puxar uma lib).
// Adequado pra uma instância única do backend (é como este sistema roda
// hoje, ver docker-compose.yml); se algum dia rodar em mais de uma
// réplica atrás de um load balancer, cada réplica teria seu próprio
// contador — precisaria virar um limitador compartilhado (Redis etc.)
// nesse cenário, não antes.
type RateLimiter struct {
	mu      sync.Mutex
	baldes  map[string]*balde
	taxa    float64 // tokens repostos por segundo
	estouro int     // capacidade máxima do balde (rajada permitida)
}

type balde struct {
	tokens      float64
	ultimaVisto time.Time
}

// NewRateLimiter cria um limitador que permite, em regime contínuo,
// requestsPerMinute requisições por minuto por IP, com uma rajada inicial
// de até `burst` requisições (útil pra uma página que dispara várias
// chamadas de uma vez ao carregar).
func NewRateLimiter(requestsPerMinute, burst int) *RateLimiter {
	rl := &RateLimiter{
		baldes:  make(map[string]*balde),
		taxa:    float64(requestsPerMinute) / 60.0,
		estouro: burst,
	}
	go rl.limpezaPeriodica()
	return rl
}

// Allow consome um token do balde de `chave` (ex.: IP) — expõe pra fora
// do pacote pra permitir teste unitário direto, sem precisar montar uma
// requisição HTTP inteira só pra exercitar a lógica do balde.
func (rl *RateLimiter) Allow(chave string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	agora := time.Now()
	b, ok := rl.baldes[chave]
	if !ok {
		// Primeira requisição desse IP: já nasce com um token a menos
		// (o que acabou de consumir), o resto da capacidade de rajada
		// disponível pras próximas.
		rl.baldes[chave] = &balde{tokens: float64(rl.estouro - 1), ultimaVisto: agora}
		return true
	}

	decorrido := agora.Sub(b.ultimaVisto).Seconds()
	b.tokens += decorrido * rl.taxa
	if b.tokens > float64(rl.estouro) {
		b.tokens = float64(rl.estouro)
	}
	b.ultimaVisto = agora

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// limpezaPeriodica remove baldes de IPs inativos há mais de 10 minutos —
// sem isso, todo IP que já bateu na API uma vez fica pra sempre em
// memória (vazamento lento, mas real, num backend de longa duração).
func (rl *RateLimiter) limpezaPeriodica() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		rl.mu.Lock()
		limite := time.Now().Add(-10 * time.Minute)
		for chave, b := range rl.baldes {
			if b.ultimaVisto.Before(limite) {
				delete(rl.baldes, chave)
			}
		}
		rl.mu.Unlock()
	}
}

// Middleware limita requisições por IP de origem. Aplicado antes da
// autenticação (protege login/refresh também, que são as rotas mais
// visadas por automação) — devolve 429 com Retry-After em vez de deixar
// a requisição passar e sobrecarregar o resto da stack.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !rl.Allow(ClientIP(r)) {
			w.Header().Set("Retry-After", "60")
			response.Error(w, http.StatusTooManyRequests, "muitas requisições — tente novamente em instantes")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ClientIP extrai o IP de origem de uma requisição — usa X-Forwarded-For
// quando presente (backend atrás de proxy reverso/nginx, ver
// frontend/Dockerfile e docker-compose.yml), com fallback pro
// RemoteAddr direto da conexão TCP. Só olha o PRIMEIRO IP da lista de
// X-Forwarded-For (o cliente original) — os demais são proxies
// intermediários, não confiáveis pra identificar quem está fazendo a
// requisição.
func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
