package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter_PermiteAteAExplosaoDeRajada(t *testing.T) {
	rl := NewRateLimiter(60, 3) // 1 token/segundo reposto, rajada de 3
	for i := 0; i < 3; i++ {
		if !rl.Allow("1.2.3.4") {
			t.Fatalf("requisição %d dentro da rajada deveria ser permitida", i+1)
		}
	}
	if rl.Allow("1.2.3.4") {
		t.Error("4ª requisição além da rajada deveria ser bloqueada")
	}
}

func TestRateLimiter_ChavesDiferentesTemBaldesIndependentes(t *testing.T) {
	rl := NewRateLimiter(60, 1)
	if !rl.Allow("ip-a") {
		t.Fatal("primeira requisição de ip-a deveria ser permitida")
	}
	if rl.Allow("ip-a") {
		t.Error("segunda requisição de ip-a (rajada=1) deveria ser bloqueada")
	}
	if !rl.Allow("ip-b") {
		t.Error("ip-b não deveria ser afetado pelo consumo de ip-a")
	}
}

func TestRateLimiter_ReponeTokensAoLongoDoTempo(t *testing.T) {
	rl := NewRateLimiter(60, 1) // 1 token/segundo, rajada 1
	if !rl.Allow("1.2.3.4") {
		t.Fatal("primeira requisição deveria ser permitida")
	}
	if rl.Allow("1.2.3.4") {
		t.Fatal("segunda requisição imediata deveria ser bloqueada")
	}

	// Simula passagem de tempo mexendo direto no balde — evita um
	// time.Sleep de verdade (deixaria o teste lento e não-determinístico
	// sob carga da máquina de CI).
	rl.mu.Lock()
	rl.baldes["1.2.3.4"].ultimaVisto = time.Now().Add(-2 * time.Second)
	rl.mu.Unlock()

	if !rl.Allow("1.2.3.4") {
		t.Error("depois de 2s (1 token/s) deveria ter token disponível de novo")
	}
}

func TestRateLimiter_Middleware_429ComRetryAfter(t *testing.T) {
	rl := NewRateLimiter(60, 1)
	handler := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/qualquer", nil)
	req.RemoteAddr = "9.9.9.9:1234"

	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req)
	if rec1.Code != http.StatusOK {
		t.Fatalf("primeira requisição: status = %d, want 200", rec1.Code)
	}

	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("segunda requisição (rajada=1): status = %d, want 429", rec2.Code)
	}
	if rec2.Header().Get("Retry-After") == "" {
		t.Error("resposta 429 deveria ter o cabeçalho Retry-After")
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		nome       string
		remoteAddr string
		xff        string
		want       string
	}{
		{"sem X-Forwarded-For, usa RemoteAddr", "203.0.113.5:54321", "", "203.0.113.5"},
		{"com X-Forwarded-For simples", "127.0.0.1:80", "198.51.100.7", "198.51.100.7"},
		{"com X-Forwarded-For de múltiplos proxies, pega o primeiro", "127.0.0.1:80", "198.51.100.7, 10.0.0.1, 10.0.0.2", "198.51.100.7"},
		{"RemoteAddr sem porta (não deveria acontecer na prática, mas não deve quebrar)", "203.0.113.5", "", "203.0.113.5"},
	}
	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddr
			if tt.xff != "" {
				req.Header.Set("X-Forwarded-For", tt.xff)
			}
			if got := ClientIP(req); got != tt.want {
				t.Errorf("ClientIP() = %q, want %q", got, tt.want)
			}
		})
	}
}
