// Testes de integração ponta a ponta: o MESMO NewRouter usado em
// produção, com repositórios reais contra um MySQL de teste (ver
// internal/testsupport) — nenhum mock. É a forma como este projeto vem
// sendo verificado a sessão inteira (curl contra o backend rodando de
// verdade); aqui é só automatizado via httptest, dirigindo o router
// diretamente em memória (sem precisar de porta TCP nem Docker do
// backend em si — só do MySQL de teste).
package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/config"
	"sejuscrh-v4/backend/internal/documentos"
	"sejuscrh-v4/backend/internal/frequencia"
	"sejuscrh-v4/backend/internal/handlers"
	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/internal/testsupport"
)

// testApp agrupa o router e os repositórios usados diretamente pelos
// testes (pra criar dados de fixture sem passar pela API HTTP quando não
// é isso que o teste em questão está verificando).
type testApp struct {
	router        http.Handler
	cfg           *config.Config
	usuarios      *repository.UsuarioRepository
	funcionarios  *repository.FuncionarioRepository
	estagiarios   *repository.EstagiarioRepository
	setores       *repository.SetorRepository
	beneficiarios *repository.BeneficiarioRepository
}

// newTestApp monta a app de teste com rate limit generoso (não deveria
// interferir em nenhum teste funcional). Testes que precisam verificar o
// rate limit em si usam newTestAppComRateLimit com um limite apertado de
// propósito — ver ratelimit_login_lockout_test.go.
func newTestApp(t *testing.T) *testApp {
	t.Helper()
	return newTestAppComRateLimit(t, 10000, 1000)
}

func newTestAppComRateLimit(t *testing.T, requestsPerMinute, burst int) *testApp {
	t.Helper()
	db := testsupport.DB(t)
	testsupport.Reset(t, db)
	enc := testsupport.Encryptor(t)
	blindKey := testsupport.BlindKey()

	usuarioRepo := repository.NewUsuarioRepository(db, enc, blindKey)
	funcionarioRepo := repository.NewFuncionarioRepository(db, enc, blindKey)
	estagiarioRepo := repository.NewEstagiarioRepository(db, enc, blindKey)
	beneficiarioRepo := repository.NewBeneficiarioRepository(db)
	feriasRepo := repository.NewFeriasRepository(db)
	estagiarioFeriasRepo := repository.NewEstagiarioFeriasRepository(db)
	transferenciaRepo := repository.NewTransferenciaRepository(db)
	auditLogRepo := repository.NewAuditLogRepository(db)
	auditLogger := audit.NewLogger(auditLogRepo)
	feriadoRepo := repository.NewFeriadoRepository(db)
	setorRepo := repository.NewSetorRepository(db)
	arquivoPDFRepo := repository.NewArquivoPDFRepository(db)
	arquivoPDFEstagiarioRepo := repository.NewArquivoPDFEstagiarioRepository(db)
	arquivoZipRepo := repository.NewArquivoZipRepository(db)
	dashboardRepo := repository.NewDashboardRepository(db)
	documentoRepo := repository.NewDocumentoRepository(db)
	documentTemplateRepo := repository.NewDocumentTemplateRepository(db)
	buscaRepo := repository.NewBuscaRepository(db)

	storage := frequencia.NewStorage(t.TempDir())
	documentoStorage := documentos.NewStorage(t.TempDir())

	cfg := &config.Config{
		JWTSecret:                  testsupport.JWTSecret(),
		JWTAccessTTL:               15 * time.Minute,
		JWTRefreshTTL:              7 * 24 * time.Hour,
		CORSAllowedOrigins:         []string{"http://localhost"},
		RateLimitRequestsPerMinute: requestsPerMinute,
		RateLimitBurst:             burst,
	}

	deps := Dependencies{
		Config:      cfg,
		Health:      handlers.NewHealthHandler(db),
		Auth:        handlers.NewAuthHandler(usuarioRepo, auditLogger, cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL),
		Usuario:     handlers.NewUsuarioHandler(usuarioRepo, auditLogger),
		Funcionario: handlers.NewFuncionarioHandler(funcionarioRepo, setorRepo, auditLogger),
		FuncionarioSub: handlers.NewFuncionarioSubrecursosHandler(
			funcionarioRepo, beneficiarioRepo, feriasRepo, transferenciaRepo, setorRepo, auditLogger,
		),
		Estagiario: handlers.NewEstagiarioHandler(estagiarioRepo, setorRepo, estagiarioFeriasRepo, auditLogger),
		AuditLog:   handlers.NewAuditLogHandler(auditLogRepo),
		Feriado:    handlers.NewFeriadoHandler(feriadoRepo, auditLogger),
		Setor:      handlers.NewSetorHandler(setorRepo, auditLogger),
		Frequencia: handlers.NewFrequenciaHandler(
			funcionarioRepo, estagiarioRepo, feriadoRepo, feriasRepo, estagiarioFeriasRepo,
			arquivoPDFRepo, arquivoPDFEstagiarioRepo, arquivoZipRepo,
			setorRepo, storage, auditLogger,
		),
		Dashboard:        handlers.NewDashboardHandler(dashboardRepo),
		Documento:        handlers.NewDocumentoHandler(documentoRepo, funcionarioRepo, estagiarioRepo, documentoStorage, auditLogger),
		DocumentTemplate: handlers.NewDocumentTemplateHandler(documentTemplateRepo, funcionarioRepo, estagiarioRepo, beneficiarioRepo, setorRepo, auditLogger),
		Busca:            handlers.NewBuscaHandler(buscaRepo),
	}

	return &testApp{
		router: NewRouter(deps), cfg: cfg,
		usuarios: usuarioRepo, funcionarios: funcionarioRepo, estagiarios: estagiarioRepo,
		setores: setorRepo, beneficiarios: beneficiarioRepo,
	}
}

// criarUsuario grava um usuário de teste (senha real, com bcrypt de
// verdade — barato o bastante pro custo default em teste) e devolve o id
// e um access token válido pra ele, pronto pra usar no header
// Authorization.
func (a *testApp) criarUsuario(t *testing.T, nome, matricula, cpf, senha string, role models.Role) (id int64, accessToken string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	id, err = a.usuarios.Create(context.Background(), &models.Usuario{
		Nome: nome, Matricula: matricula, PasswordHash: string(hash), Role: role, CPF: cpf,
	})
	if err != nil {
		t.Fatalf("criando usuário de teste: %v", err)
	}
	return id, a.mintToken(t, id, string(role), matricula, appmiddleware.TokenTypeAccess)
}

// mintToken assina um JWT no mesmo formato que AuthHandler.issueTokenPair
// produz — não precisa passar pelo endpoint de login pra testar rotas
// protegidas; usar mesmo formato de claims garante que o teste bate com o
// que Auth()/RequireRole() de verdade esperam.
func (a *testApp) mintToken(t *testing.T, userID int64, role, matricula, typ string) string {
	t.Helper()
	now := time.Now()
	claims := appmiddleware.Claims{
		Typ: typ,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			Subject:   matricula,
		},
	}
	if typ == appmiddleware.TokenTypeAccess {
		claims.UserID = userID
		claims.Role = role
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.cfg.JWTSecret)
	if err != nil {
		t.Fatalf("assinando token de teste: %v", err)
	}
	return token
}

// cpfValidoDeTeste gera um CPF com dígito verificador válido a partir de
// uma base de 9 dígitos — necessário porque, ao contrário dos
// repositórios (testados com strings opacas quaisquer, ver
// internal/repository), os HANDLERS de funcionário/estagiário/usuário
// VALIDAM o formato do CPF antes de aceitar (ver internal/validate.CPF),
// então um teste que passa pela API HTTP de verdade precisa de um CPF
// com dígito verificador correto. Mesmo algoritmo Mod11 de
// internal/validate/cpf.go — não testa o algoritmo em si (já coberto em
// internal/validate/cpf_test.go), só gera dado de teste válido.
func cpfValidoDeTeste(base9 string) string {
	digits := []byte(base9)
	digits = append(digits, digitoVerificadorDeTeste(digits, 9))
	digits = append(digits, digitoVerificadorDeTeste(digits, 10))
	return string(digits)
}

func digitoVerificadorDeTeste(digits []byte, pos int) byte {
	weight := pos + 1
	sum := 0
	for i := 0; i < pos; i++ {
		sum += int(digits[i]-'0') * weight
		weight--
	}
	rem := sum % 11
	if rem < 2 {
		return '0'
	}
	return byte('0' + (11 - rem))
}

// doJSON monta e dispara uma requisição contra o router em memória
// (httptest, sem porta TCP), devolvendo o status e o corpo decodificado
// do envelope padrão (`{"data": ...}` ou `{"error": ...}`).
func (a *testApp) doJSON(t *testing.T, method, path, token string, body any) (status int, data map[string]any) {
	t.Helper()
	var bodyReader *strings.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		bodyReader = strings.NewReader(string(raw))
	} else {
		bodyReader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)

	var envelope map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatalf("resposta não é JSON válido: %v — corpo: %s", err, rec.Body.String())
		}
	}
	return rec.Code, envelope
}

// ---------------------------------------------------------------------
// Autenticação / RBAC
// ---------------------------------------------------------------------

func TestLogin_SucessoEFalha(t *testing.T) {
	app := newTestApp(t)
	app.criarUsuario(t, "Fulano Admin", "MAT-LOGIN", "cpf-login-1", "SenhaForte@123", models.RoleAdmin)

	t.Run("credenciais corretas devolve access+refresh", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/auth/login", "", map[string]string{
			"cpf": "cpf-login-1", "senha": "SenhaForte@123",
		})
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		inner, _ := data["data"].(map[string]any)
		if inner["access_token"] == nil || inner["refresh_token"] == nil {
			t.Errorf("resposta de login sem access_token/refresh_token: %+v", data)
		}
	})

	t.Run("senha errada", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodPost, "/api/auth/login", "", map[string]string{
			"cpf": "cpf-login-1", "senha": "senha-errada",
		})
		if status != http.StatusUnauthorized {
			t.Errorf("status com senha errada = %d, want 401", status)
		}
	})

	t.Run("cpf inexistente", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodPost, "/api/auth/login", "", map[string]string{
			"cpf": "cpf-nao-cadastrado", "senha": "qualquer",
		})
		if status != http.StatusUnauthorized {
			t.Errorf("status com cpf inexistente = %d, want 401", status)
		}
	})
}

func TestAuth_SemTokenEComTokenInvalido(t *testing.T) {
	app := newTestApp(t)

	status, _ := app.doJSON(t, http.MethodGet, "/api/funcionarios", "", nil)
	if status != http.StatusUnauthorized {
		t.Errorf("sem token: status = %d, want 401", status)
	}

	status, _ = app.doJSON(t, http.MethodGet, "/api/funcionarios", "token-invalido-qualquer", nil)
	if status != http.StatusUnauthorized {
		t.Errorf("token inválido: status = %d, want 401", status)
	}
}

func TestAuth_RefreshTokenNaoAutenticaRotaProtegida(t *testing.T) {
	// Bug de segurança já corrigido nesta base (ver BACKLOG.md item 1) —
	// este teste é a garantia automatizada de que não volta a acontecer.
	app := newTestApp(t)
	refreshToken := app.mintToken(t, 1, "admin", "MAT-X", appmiddleware.TokenTypeRefresh)

	status, _ := app.doJSON(t, http.MethodGet, "/api/funcionarios", refreshToken, nil)
	if status != http.StatusUnauthorized {
		t.Errorf("refresh token usado como access token: status = %d, want 401", status)
	}
}

func TestRBAC_SecretariaNaoEscreve(t *testing.T) {
	app := newTestApp(t)
	_, token := app.criarUsuario(t, "Secretaria", "MAT-SEC", "cpf-sec", "SenhaForte@123", models.RoleSecretaria)

	status, _ := app.doJSON(t, http.MethodGet, "/api/funcionarios", token, nil)
	if status != http.StatusOK {
		t.Errorf("secretaria deveria conseguir LER funcionários: status = %d, want 200", status)
	}

	status, _ = app.doJSON(t, http.MethodPost, "/api/funcionarios", token, map[string]any{"nome": "Alguém", "status": "ativo"})
	if status != http.StatusForbidden {
		t.Errorf("secretaria tentando ESCREVER funcionário: status = %d, want 403", status)
	}
}

func TestRBAC_RHNaoGerenciaUsuarios(t *testing.T) {
	app := newTestApp(t)
	_, token := app.criarUsuario(t, "RH", "MAT-RH", "cpf-rh", "SenhaForte@123", models.RoleRH)

	status, _ := app.doJSON(t, http.MethodGet, "/api/usuarios", token, nil)
	if status != http.StatusForbidden {
		t.Errorf("rh tentando listar usuários (só admin): status = %d, want 403", status)
	}
}
