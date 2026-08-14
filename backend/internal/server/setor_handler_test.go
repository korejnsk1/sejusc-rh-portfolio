package server

import (
	"net/http"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

func TestSetorHTTP_CriarListarAtualizar(t *testing.T) {
	app := newTestApp(t)
	_, tokenRH := app.criarUsuario(t, "RH Operador", "MAT-SETOR-RH", "cpf-setor-rh", "SenhaForte@123", models.RoleRH)
	_, tokenSecretaria := app.criarUsuario(t, "Secretaria", "MAT-SETOR-SEC", "cpf-setor-sec", "SenhaForte@123", models.RoleSecretaria)

	var setorID float64

	t.Run("secretaria não cria setor (403)", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodPost, "/api/setores", tokenSecretaria, map[string]any{"nome": "SEAI"})
		if status != http.StatusForbidden {
			t.Errorf("status = %d, want 403", status)
		}
	})

	t.Run("rh cria setor", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/setores", tokenRH, map[string]any{"nome": "SEAI"})
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		setorID = inner["id"].(float64)
		if setorID == 0 {
			t.Fatal("id retornado é 0")
		}
	})

	t.Run("nome duplicado dá 409", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/setores", tokenRH, map[string]any{"nome": "SEAI"})
		if status != http.StatusConflict {
			t.Errorf("status = %d, want 409: %+v", status, data)
		}
	})

	t.Run("secretaria consegue LISTAR (leitura livre)", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodGet, "/api/setores", tokenSecretaria, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		items := data["data"].([]any)
		if len(items) != 1 {
			t.Errorf("len(items) = %d, want 1", len(items))
		}
	})

	t.Run("rh desativa o setor", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPut, "/api/setores/"+itoa(setorID), tokenRH, map[string]any{
			"nome": "SEAI", "ativo": false,
		})
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}

		status, data = app.doJSON(t, http.MethodGet, "/api/setores?ativo=true", tokenSecretaria, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		if len(data["data"].([]any)) != 0 {
			t.Error("setor desativado não deveria aparecer em ?ativo=true")
		}
	})

	t.Run("atualizar setor inexistente dá 404", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodPut, "/api/setores/999999", tokenRH, map[string]any{"nome": "X", "ativo": true})
		if status != http.StatusNotFound {
			t.Errorf("status = %d, want 404", status)
		}
	})
}

// TestFuncionarioHTTP_SetorID cobre a integração funcionário↔setor pela
// API: setor_id inexistente/inativo é rejeitado antes de gravar, e um
// funcionário criado com setor_id válido devolve secretaria_lotacao
// (nome resolvido via JOIN) na leitura.
func TestFuncionarioHTTP_SetorID(t *testing.T) {
	app := newTestApp(t)
	_, tokenRH := app.criarUsuario(t, "RH Operador", "MAT-FSETOR-RH", "cpf-fsetor-rh", "SenhaForte@123", models.RoleRH)

	status, data := app.doJSON(t, http.MethodPost, "/api/setores", tokenRH, map[string]any{"nome": "GTI"})
	if status != http.StatusCreated {
		t.Fatalf("criar setor: status = %d, want 201: %+v", status, data)
	}
	setorID := data["data"].(map[string]any)["id"].(float64)

	status, data = app.doJSON(t, http.MethodPost, "/api/setores", tokenRH, map[string]any{"nome": "Setor Inativo"})
	if status != http.StatusCreated {
		t.Fatalf("criar setor inativo: status = %d, want 201: %+v", status, data)
	}
	setorInativoID := data["data"].(map[string]any)["id"].(float64)
	status, data = app.doJSON(t, http.MethodPut, "/api/setores/"+itoa(setorInativoID), tokenRH, map[string]any{"nome": "Setor Inativo", "ativo": false})
	if status != http.StatusOK {
		t.Fatalf("desativar setor: status = %d, want 200: %+v", status, data)
	}

	t.Run("setor_id inexistente dá 404", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
			"nome": "Sem Setor Valido", "status": "ativo", "cpf": cpfValidoDeTeste("200000001"), "setor_id": 999999,
		})
		if status != http.StatusNotFound {
			t.Errorf("status = %d, want 404: %+v", status, data)
		}
	})

	t.Run("setor_id inativo dá 400", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
			"nome": "Setor Inativo Demais", "status": "ativo", "cpf": cpfValidoDeTeste("200000002"), "setor_id": setorInativoID,
		})
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400: %+v", status, data)
		}
	})

	t.Run("setor_id válido cria e reflete na leitura", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
			"nome": "Com Setor", "status": "ativo", "cpf": cpfValidoDeTeste("200000003"), "setor_id": setorID,
		})
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %+v", status, data)
		}
		id := data["data"].(map[string]any)["id"].(float64)

		status, data = app.doJSON(t, http.MethodGet, "/api/funcionarios/"+itoa(id), tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		if inner["setor_id"].(float64) != setorID {
			t.Errorf("setor_id = %v, want %v", inner["setor_id"], setorID)
		}
		if inner["secretaria_lotacao"] != "GTI" {
			t.Errorf("secretaria_lotacao = %v, want %q", inner["secretaria_lotacao"], "GTI")
		}
	})
}

// TestTransferenciaHTTP_MoveOFuncionarioDeSetor confirma, via HTTP, que
// registrar uma transferência realmente move o funcionário — não só grava
// histórico (bug real corrigido, ver models.FuncionarioTransferencia).
func TestTransferenciaHTTP_MoveOFuncionarioDeSetor(t *testing.T) {
	app := newTestApp(t)
	_, tokenRH := app.criarUsuario(t, "RH Operador", "MAT-TRANSF-RH", "cpf-transf-rh", "SenhaForte@123", models.RoleRH)

	status, data := app.doJSON(t, http.MethodPost, "/api/setores", tokenRH, map[string]any{"nome": "Origem"})
	if status != http.StatusCreated {
		t.Fatalf("criar setor origem: status = %d: %+v", status, data)
	}
	origemID := data["data"].(map[string]any)["id"].(float64)

	status, data = app.doJSON(t, http.MethodPost, "/api/setores", tokenRH, map[string]any{"nome": "Destino"})
	if status != http.StatusCreated {
		t.Fatalf("criar setor destino: status = %d: %+v", status, data)
	}
	destinoID := data["data"].(map[string]any)["id"].(float64)

	status, data = app.doJSON(t, http.MethodPost, "/api/funcionarios", tokenRH, map[string]any{
		"nome": "Vai Mudar De Setor", "status": "ativo", "cpf": cpfValidoDeTeste("200000004"), "setor_id": origemID,
	})
	if status != http.StatusCreated {
		t.Fatalf("criar funcionario: status = %d: %+v", status, data)
	}
	funcionarioID := data["data"].(map[string]any)["id"].(float64)

	status, data = app.doJSON(t, http.MethodPost, "/api/funcionarios/"+itoa(funcionarioID)+"/transferencias", tokenRH, map[string]any{
		"para_setor_id": destinoID,
	})
	if status != http.StatusCreated {
		t.Fatalf("criar transferencia: status = %d, want 201: %+v", status, data)
	}

	status, data = app.doJSON(t, http.MethodGet, "/api/funcionarios/"+itoa(funcionarioID), tokenRH, nil)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200: %+v", status, data)
	}
	inner := data["data"].(map[string]any)
	if inner["setor_id"].(float64) != destinoID {
		t.Errorf("setor_id do funcionário após a transferência = %v, want %v (não mudou de verdade)", inner["setor_id"], destinoID)
	}

	status, data = app.doJSON(t, http.MethodGet, "/api/funcionarios/"+itoa(funcionarioID)+"/transferencias", tokenRH, nil)
	if status != http.StatusOK {
		t.Fatalf("listar transferencias: status = %d: %+v", status, data)
	}
	historico := data["data"].([]any)
	if len(historico) != 1 {
		t.Fatalf("len(historico) = %d, want 1", len(historico))
	}
	primeira := historico[0].(map[string]any)
	if primeira["de_lotacao"] != "Origem" || primeira["para_lotacao"] != "Destino" {
		t.Errorf("de/para_lotacao = %v/%v, want Origem/Destino", primeira["de_lotacao"], primeira["para_lotacao"])
	}

	t.Run("sem para_setor_id dá 400", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodPost, "/api/funcionarios/"+itoa(funcionarioID)+"/transferencias", tokenRH, map[string]any{})
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400: %+v", status, data)
		}
	})
}
