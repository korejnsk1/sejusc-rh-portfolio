package server

import (
	"net/http"
	"strconv"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

func TestFuncionarioHTTP_CriarListarBuscarAtualizarDesligarRestaurar(t *testing.T) {
	app := newTestApp(t)
	_, tokenRH := app.criarUsuario(t, "RH Operador", "MAT-RH-1", "cpf-rh-1", "SenhaForte@123", models.RoleRH)

	cpfPrincipal := cpfValidoDeTeste("100000001")
	var funcionarioID float64

	t.Run("criar", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
			"nome": "Funcionário Via HTTP", "cargo": "ASSESSOR I", "status": "ativo", "cpf": cpfPrincipal,
		})
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		funcionarioID = inner["id"].(float64)
		if funcionarioID == 0 {
			t.Fatal("id retornado é 0")
		}
	})

	t.Run("cpf duplicado dá 409", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
			"nome": "Outro Funcionário", "status": "ativo", "cpf": cpfPrincipal,
		})
		if status != http.StatusConflict {
			t.Errorf("status = %d, want 409: %+v", status, data)
		}
	})

	t.Run("status ausente no create vira \"ativo\" por padrão", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
			"nome": "Sem Status", "cpf": cpfValidoDeTeste("100000002"),
		})
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %+v", status, data)
		}
	})

	t.Run("data de nascimento absurda no create dá 400", func(t *testing.T) {
		// Bug real de dado (não de código) achado ao construir esta
		// validação — ver BACKLOG.md item 11: já existe em produção um
		// funcionário com data_nascimento=1111-01-01, claramente um valor
		// nunca preenchido de verdade. validate.Data trava isso pra dado
		// NOVO (Create), sem tentar corrigir retroativamente quem já está
		// salvo assim.
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
			"nome": "Data Absurda", "status": "ativo", "cpf": cpfValidoDeTeste("100000003"),
			"data_nascimento": "1111-01-01",
		})
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400: %+v", status, data)
		}
	})

	t.Run("data de nascimento no futuro no create dá 400", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
			"nome": "Data Futura", "status": "ativo", "cpf": cpfValidoDeTeste("100000004"),
			"data_nascimento": "2099-01-01",
		})
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400: %+v", status, data)
		}
	})

	t.Run("data de nascimento plausível no create passa", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
			"nome": "Data Plausível", "status": "ativo", "cpf": cpfValidoDeTeste("100000005"),
			"data_nascimento": "1990-05-10",
		})
		if status != http.StatusCreated {
			t.Errorf("status = %d, want 201: %+v", status, data)
		}
	})

	t.Run("status vazio no update dá 400 (não 500)", func(t *testing.T) {
		// Bug real já corrigido nesta base (ver BACKLOG.md item 4): Update
		// é substituição completa, sem status no corpo o Go zera pra "" e
		// isso ia direto pro UPDATE ... SET status = '', que o MySQL
		// rejeita contra a coluna ENUM em modo estrito (500 genérico). Ao
		// contrário do Create, Update EXIGE status explícito (não tem
		// "valor anterior" pra herdar sem o cliente mandar o registro
		// inteiro de volta, como a doc do handler explica).
		status, data := app.doJSON(t, http.MethodPut, "/api/funcionarios/"+itoa(funcionarioID), tokenRH, map[string]any{
			"nome": "Sem Status No Update", "cpf": cpfPrincipal,
		})
		if status != http.StatusBadRequest {
			t.Errorf("status ausente no PUT: status = %d, want 400: %+v", status, data)
		}
	})

	t.Run("buscar por id", func(t *testing.T) {
		path := "/api/funcionarios/" + itoa(funcionarioID)
		status, data := app.doJSON(t, http.MethodGet, path, tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		if inner["nome"] != "Funcionário Via HTTP" {
			t.Errorf("nome = %v, want %q", inner["nome"], "Funcionário Via HTTP")
		}
		// CPF nunca deve vir cru e sem intenção na resposta de get — na
		// verdade o handler ATUALMENTE devolve o CPF em claro no JSON de
		// resposta (é assim que o formulário de edição pré-preenche o
		// campo); o que este teste garante é só que o valor bate com o
		// que foi cadastrado, não que fique oculto (ver API.md).
		if inner["cpf"] != cpfPrincipal {
			t.Errorf("cpf = %v, want %q", inner["cpf"], cpfPrincipal)
		}
	})

	t.Run("buscar id inexistente dá 404", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodGet, "/api/funcionarios/999999", tokenRH, nil)
		if status != http.StatusNotFound {
			t.Errorf("status = %d, want 404", status)
		}
	})

	t.Run("listar inclui o criado", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodGet, "/api/funcionarios?nome=Via+HTTP", tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		items := inner["items"].([]any)
		if len(items) != 1 {
			t.Errorf("List(nome=Via HTTP) = %d itens, want 1", len(items))
		}
	})

	t.Run("atualizar", func(t *testing.T) {
		path := "/api/funcionarios/" + itoa(funcionarioID)
		status, data := app.doJSON(t, http.MethodPut, path, tokenRH, map[string]any{
			"nome": "Nome Atualizado Via HTTP", "status": "ativo", "cpf": cpfPrincipal,
		})
		if status != http.StatusOK {
			t.Fatalf("PUT status = %d, want 200: %+v", status, data)
		}
		_, data = app.doJSON(t, http.MethodGet, path, tokenRH, nil)
		inner := data["data"].(map[string]any)
		if inner["nome"] != "Nome Atualizado Via HTTP" {
			t.Errorf("nome após update = %v, want %q", inner["nome"], "Nome Atualizado Via HTTP")
		}
	})

	t.Run("desligar (soft delete) e restaurar", func(t *testing.T) {
		path := "/api/funcionarios/" + itoa(funcionarioID)
		status, data := app.doJSON(t, http.MethodDelete, path, tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("DELETE status = %d, want 200: %+v", status, data)
		}

		status, _ = app.doJSON(t, http.MethodGet, path, tokenRH, nil)
		if status != http.StatusNotFound {
			t.Errorf("GET após desligar: status = %d, want 404 (soft delete some da leitura normal)", status)
		}

		status, data = app.doJSON(t, http.MethodPost, path+"/restaurar", tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("restaurar: status = %d, want 200: %+v", status, data)
		}
		status, data = app.doJSON(t, http.MethodGet, path, tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("GET após restaurar: status = %d, want 200: %+v", status, data)
		}
	})
}

// itoa converte um float64 de resposta JSON (json.Unmarshal decodifica
// number sempre como float64) pro texto do id, pra montar a URL.
func itoa(f float64) string {
	return strconv.FormatInt(int64(f), 10)
}
