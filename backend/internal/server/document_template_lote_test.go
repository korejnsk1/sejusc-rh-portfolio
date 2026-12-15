package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/migrations"
)

// modeloDeclaracaoBens extrai o .docx gravado pela migration 000013 — os
// testes truncam document_templates, então ele não está no banco aqui.
func modeloDeclaracaoBens(t *testing.T) []byte {
	t.Helper()
	sql, err := migrations.FS.ReadFile("000013_template_declaracao_bens.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, resto, ok := strings.Cut(string(sql), "FROM_BASE64('")
	if !ok {
		t.Fatal("FROM_BASE64 não encontrado na migration")
	}
	b64, _, _ := strings.Cut(resto, "'")
	docx, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(b64), ""))
	if err != nil {
		t.Fatal(err)
	}
	return docx
}

func (a *testApp) gerarLote(t *testing.T, token string, templateID float64, corpo map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(corpo)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/document-templates/"+itoa(templateID)+"/gerar-lote", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	return rec
}

func TestDocumentTemplateHTTP_GerarLoteDeclaracaoDeBens(t *testing.T) {
	app := newTestApp(t)
	ctx := context.Background()
	_, tokenRH := app.criarUsuario(t, "RH Lote", "MAT-RH-LOTE", "cpf-rh-lote", "SenhaForte@123", models.RoleRH)
	_, tokenSecretaria := app.criarUsuario(t, "Secretaria Lote", "MAT-SEC-LOTE", "cpf-sec-lote", "SenhaForte@123", models.RoleSecretaria)

	secexID, err := app.setores.Create(ctx, "SECEX", nil)
	if err != nil {
		t.Fatal(err)
	}
	gerhID, err := app.setores.Create(ctx, "GERH", &secexID)
	if err != nil {
		t.Fatal(err)
	}

	// Dois homônimos de propósito: os arquivos não podem se sobrescrever.
	var ids []int64
	for i, f := range []models.Funcionario{
		{Nome: "João da Conceição", Matricula: strPtr("111.111-1 A"), Cargo: strPtr("Assessor I")},
		{Nome: "João da Conceição", Matricula: strPtr("222.222-2 B"), Cargo: strPtr("Assessor II")},
		{Nome: "Maria Souza", Matricula: strPtr("333.333-3 C"), Cargo: strPtr("Gerente")},
	} {
		f.Status, f.SetorID = "ativo", &gerhID
		f.CPF = cpfValidoDeTeste(fmt.Sprintf("12345678%d", i))
		id, err := app.funcionarios.Create(ctx, &f)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}

	_, data := app.uploadTemplate(t, tokenRH, map[string]string{"nome": "Declaração Anual de Bens"}, "modelo.docx", modeloDeclaracaoBens(t))
	templateID := data["data"].(map[string]any)["id"].(float64)

	t.Run("gera um docx por servidor, preenchido", func(t *testing.T) {
		rec := app.gerarLote(t, tokenRH, templateID, map[string]any{
			"tipo_pessoa": "funcionario", "pessoa_ids": append(ids, ids[0]), "ano": 2027, // id repetido é ignorado
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "Declaracao_Anual_de_Bens_2027.zip") {
			t.Errorf("Content-Disposition = %q", cd)
		}
		zr, err := zip.NewReader(bytes.NewReader(rec.Body.Bytes()), int64(rec.Body.Len()))
		if err != nil {
			t.Fatal(err)
		}
		if len(zr.File) != 3 {
			t.Fatalf("arquivos no zip = %d, want 3", len(zr.File))
		}
		esperado := map[string][]string{
			"Joao_da_Conceicao.docx":   {"João da Conceição", "111.111-1 A", "Assessor I<"},
			"Joao_da_Conceicao_2.docx": {"João da Conceição", "222.222-2 B", "Assessor II<"},
			"Maria_Souza.docx":         {"Maria Souza", "333.333-3 C", "Gerente"},
		}
		for _, f := range zr.File {
			textos, ok := esperado[f.Name]
			if !ok {
				t.Errorf("arquivo inesperado no zip: %s", f.Name)
				continue
			}
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			docx, err := io.ReadAll(rc) // valida o CRC também
			rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			xml := string(documentXMLDe(t, docx))
			for _, s := range append(textos, "LOTAÇÃO: SECEX/GERH", "DECLARAÇÃO ANUAL DE BENS - 2027", " 2027.<") {
				if !strings.Contains(xml, s) {
					t.Errorf("%s não contém %q", f.Name, s)
				}
			}
			if strings.Contains(xml, "{{") {
				t.Errorf("%s ficou com placeholder não resolvido", f.Name)
			}
		}
	})

	erros := []struct {
		nome  string
		token string
		corpo map[string]any
		want  int
	}{
		{"secretaria não pode", tokenSecretaria, map[string]any{"tipo_pessoa": "funcionario", "pessoa_ids": ids}, http.StatusForbidden},
		{"lista vazia", tokenRH, map[string]any{"tipo_pessoa": "funcionario", "pessoa_ids": []int64{}}, http.StatusBadRequest},
		{"tipo inválido", tokenRH, map[string]any{"tipo_pessoa": "x", "pessoa_ids": ids}, http.StatusBadRequest},
		{"ano inválido", tokenRH, map[string]any{"tipo_pessoa": "funcionario", "pessoa_ids": ids, "ano": 27}, http.StatusBadRequest},
		{"acima do limite", tokenRH, map[string]any{"tipo_pessoa": "funcionario", "pessoa_ids": make([]int64, 2001)}, http.StatusBadRequest},
		{"servidor inexistente", tokenRH, map[string]any{"tipo_pessoa": "funcionario", "pessoa_ids": []int64{ids[0], 999999}}, http.StatusNotFound},
	}
	for _, c := range erros {
		t.Run(c.nome, func(t *testing.T) {
			if rec := app.gerarLote(t, c.token, templateID, c.corpo); rec.Code != c.want {
				t.Errorf("status = %d, want %d: %s", rec.Code, c.want, rec.Body.String())
			}
		})
	}
}
