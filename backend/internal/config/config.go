// Package config carrega e valida a configuração da aplicação a partir de
// variáveis de ambiente (arquivo .env em desenvolvimento, env vars reais em
// produção/Docker).
package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config agrega toda configuração necessária para subir a aplicação.
type Config struct {
	AppEnv string
	Port   string

	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration

	// JWTSecret assina os tokens de acesso emitidos no login.
	JWTSecret     []byte
	JWTAccessTTL  time.Duration
	JWTRefreshTTL time.Duration

	// FieldEncryptionKey é a chave AES-256 (32 bytes) usada para
	// criptografar campos sensíveis (CPF, RG, dados bancários, etc.)
	// antes de persistir no banco. Veja internal/crypto.
	FieldEncryptionKey []byte

	// BlindIndexKey é a chave HMAC usada para gerar índices cegos
	// (hash determinístico) que permitem buscar/garantir unicidade de
	// campos criptografados (ex.: localizar um funcionário pelo CPF)
	// sem expor o valor em texto claro no banco.
	BlindIndexKey []byte

	CORSAllowedOrigins []string

	// ArquivosDir é onde folhas de frequência (PDF) e lotes (ZIP) são
	// gravados em disco — precisa ser um volume persistente (ver
	// docker-compose.yml, serviço `backend`), senão os arquivos somem
	// toda vez que o container é recriado.
	ArquivosDir string

	// RateLimitRequestsPerMinute/RateLimitBurst configuram o limitador de
	// taxa por IP aplicado a toda a API (ver internal/middleware.RateLimiter).
	// Bloqueio de CONTA por tentativas de login seguidas é separado (ver
	// internal/handlers/login_lockout.go) e não tem variável de ambiente —
	// os limites (5 tentativas, 15min) são deliberadamente fixos, não é um
	// parâmetro que se ajusta por ambiente do jeito que o rate limit geral é.
	RateLimitRequestsPerMinute int
	RateLimitBurst             int
}

// Load lê o .env (se existir) e as variáveis de ambiente, retornando uma
// Config validada. Falha alto (erro) se segredos obrigatórios estiverem
// ausentes ou com tamanho inválido — preferimos não subir a aplicação a
// subir com criptografia mal configurada.
func Load() (*Config, error) {
	_ = godotenv.Load() // ignora erro: em produção as env vars já existem

	cfg := &Config{
		AppEnv: getEnv("APP_ENV", "development"),
		Port:   getEnv("APP_PORT", "8001"),

		DBHost:     getEnv("DB_HOST", "db"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "sejuscrh"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "sejuscrh_v4"),

		DBMaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),

		JWTAccessTTL:  getEnvDuration("JWT_ACCESS_TTL", 15*time.Minute),
		JWTRefreshTTL: getEnvDuration("JWT_REFRESH_TTL", 7*24*time.Hour),

		ArquivosDir: getEnv("ARQUIVOS_DIR", "/data/arquivos"),

		// Padrão generoso o bastante pra não incomodar uso normal (uma
		// tela carregando várias chamadas de uma vez cabe na rajada) mas
		// suficiente pra barrar varredura/scraping automatizado.
		RateLimitRequestsPerMinute: getEnvInt("RATE_LIMIT_RPM", 120),
		RateLimitBurst:             getEnvInt("RATE_LIMIT_BURST", 40),
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		return nil, fmt.Errorf("JWT_SECRET ausente ou muito curto (mínimo 32 caracteres); gere um com scripts/gen-secrets.sh")
	}
	cfg.JWTSecret = []byte(jwtSecret)

	fieldKey, err := decodeKey("FIELD_ENCRYPTION_KEY", 32)
	if err != nil {
		return nil, err
	}
	cfg.FieldEncryptionKey = fieldKey

	blindKey, err := decodeKey("BLIND_INDEX_KEY", 32)
	if err != nil {
		return nil, err
	}
	cfg.BlindIndexKey = blindKey

	cfg.CORSAllowedOrigins = getEnvList("CORS_ALLOWED_ORIGINS",
		// Padrão cobre os dois jeitos de rodar o frontend em dev: o build
		// containerizado (nginx, atrás de FRONTEND_PORT) e `npm run dev`
		// direto (Vite, porta 5173) — sem os dois aqui, quem estiver
		// rodando `npm run dev` toma bloqueio de CORS do navegador ao
		// chamar a API, já que api.js fala direto com o backend (não
		// passa pelo proxy do nginx nesse modo).
		[]string{"http://localhost:8081", "http://localhost:5173"},
	)

	return cfg, nil
}

// MySQLDSN monta a connection string do driver go-sql-driver/mysql.
// parseTime=true permite escanear colunas DATE/DATETIME direto em time.Time.
func (c *Config) MySQLDSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci&loc=Local",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName,
	)
}

func decodeKey(envVar string, expectedLen int) ([]byte, error) {
	raw := os.Getenv(envVar)
	if raw == "" {
		return nil, fmt.Errorf("%s ausente; gere uma chave com scripts/gen-secrets.sh", envVar)
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("%s inválida: deve ser base64 (%w)", envVar, err)
	}
	if len(key) != expectedLen {
		return nil, fmt.Errorf("%s deve ter %d bytes após decodificar de base64, tem %d", envVar, expectedLen, len(key))
	}
	return key, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// getEnvList lê uma lista separada por vírgulas (ex.:
// "http://localhost:8081,http://localhost:5173"), removendo espaços em
// volta de cada item. Fallback é usado só se a env var estiver ausente.
func getEnvList(key string, fallback []string) []string {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
