package server

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

// upload monta e dispara um POST multipart/form-data em /api/documentos —
// reflete exatamente como um <form> de upload real enviaria (mesmo padrão
// testado manualmente via curl -F ao construir este endpoint).
func (a *testApp) upload(t *testing.T, token string, campos map[string]string, nomeArquivo string, conteudo []byte) (status int, data map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range campos {
		if err := w.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	part, err := w.CreateFormFile("arquivo", nomeArquivo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(conteudo); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/documentos", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)

	var envelope map[string]any
	if rec.Body.Len() > 0 {
		_ = json.Unmarshal(rec.Body.Bytes(), &envelope)
	}
	return rec.Code, envelope
}

func TestDocumentoHTTP_UploadListarBaixarArquivarExcluir(t *testing.T) {
	app := newTestApp(t)
	_, tokenRH := app.criarUsuario(t, "RH Documentos", "MAT-RH-DOC", "cpf-rh-doc", "SenhaForte@123", models.RoleRH)

	funcionarioID, err := app.funcionarios.Create(context.Background(), novoFuncionarioParaDocumento())
	if err != nil {
		t.Fatal(err)
	}

	conteudo := []byte("conteudo de teste do documento")
	var documentoID float64

	t.Run("upload", func(t *testing.T) {
		status, data := app.upload(t, tokenRH, map[string]string{
			"funcionario_id": itoa(float64(funcionarioID)),
			"tipo_documento": "RG",
		}, "documento.pdf", conteudo)
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		documentoID = inner["id"].(float64)
		if inner["created_at"] == nil || inner["created_at"] == "0001-01-01T00:00:00Z" {
			t.Errorf("created_at = %v — bug real já corrigido nesta base (rebuscar o registro antes de responder)", inner["created_at"])
		}
	})

	t.Run("extensão não permitida dá 400", func(t *testing.T) {
		status, _ := app.upload(t, tokenRH, map[string]string{
			"funcionario_id": itoa(float64(funcionarioID)),
		}, "script.exe", []byte("x"))
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", status)
		}
	})

	t.Run("sem dono informado dá 400", func(t *testing.T) {
		status, _ := app.upload(t, tokenRH, map[string]string{}, "doc.pdf", conteudo)
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", status)
		}
	})

	t.Run("listar por funcionário", func(t *testing.T) {
		path := "/api/funcionarios/" + itoa(float64(funcionarioID)) + "/documentos"
		status, data := app.doJSON(t, http.MethodGet, path, tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		items := data["data"].([]any)
		if len(items) != 1 {
			t.Errorf("len(items) = %d, want 1", len(items))
		}
	})

	t.Run("baixar — bytes idênticos ao enviado", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/documentos/"+itoa(documentoID), nil)
		req.Header.Set("Authorization", "Bearer "+tokenRH)
		rec := httptest.NewRecorder()
		app.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if !bytes.Equal(rec.Body.Bytes(), conteudo) {
			t.Errorf("conteúdo baixado difere do enviado: got %q, want %q", rec.Body.Bytes(), conteudo)
		}
	})

	t.Run("arquivar tira da listagem padrão", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodPut, "/api/documentos/"+itoa(documentoID)+"/arquivar", tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("arquivar: status = %d, want 200", status)
		}
		path := "/api/funcionarios/" + itoa(float64(funcionarioID)) + "/documentos"
		_, data := app.doJSON(t, http.MethodGet, path, tokenRH, nil)
		if len(data["data"].([]any)) != 0 {
			t.Error("listagem padrão deveria excluir documento arquivado")
		}
		_, data = app.doJSON(t, http.MethodGet, path+"?incluir_arquivados=true", tokenRH, nil)
		if len(data["data"].([]any)) != 1 {
			t.Error("listagem com incluir_arquivados=true deveria trazer o documento arquivado")
		}
	})

	t.Run("excluir e baixar depois dá 404", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodDelete, "/api/documentos/"+itoa(documentoID), tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("excluir: status = %d, want 200", status)
		}
		req := httptest.NewRequest(http.MethodGet, "/api/documentos/"+itoa(documentoID), nil)
		req.Header.Set("Authorization", "Bearer "+tokenRH)
		rec := httptest.NewRecorder()
		app.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("baixar após excluir: status = %d, want 404", rec.Code)
		}
	})
}

func TestDocumentoHTTP_SecretariaNaoFazUpload(t *testing.T) {
	app := newTestApp(t)
	_, tokenSecretaria := app.criarUsuario(t, "Secretaria", "MAT-SEC-DOC", "cpf-sec-doc", "SenhaForte@123", models.RoleSecretaria)

	funcionarioID, err := app.funcionarios.Create(context.Background(), novoFuncionarioParaDocumento())
	if err != nil {
		t.Fatal(err)
	}

	status, _ := app.upload(t, tokenSecretaria, map[string]string{
		"funcionario_id": itoa(float64(funcionarioID)),
	}, "doc.pdf", []byte("x"))
	if status != http.StatusForbidden {
		t.Errorf("secretaria tentando upload: status = %d, want 403", status)
	}
}

func novoFuncionarioParaDocumento() *models.Funcionario {
	return &models.Funcionario{Nome: "Dono De Documento HTTP", Status: "ativo", CPF: "cpf-doc-http"}
}
