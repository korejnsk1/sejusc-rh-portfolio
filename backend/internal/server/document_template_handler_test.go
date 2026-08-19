package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sejuscrh-v4/backend/internal/models"
)

// docxDeTeste monta um .docx mínimo, mas real (zip válido com
// word/document.xml), com o corpo de texto informado — o bastante pro
// motor de internal/doctemplate abrir e processar. Mesma ideia de
// internal/doctemplate/doctemplate_test.go, duplicada aqui de propósito:
// um pacote de teste não deveria depender de detalhes internos de outro.
func docxDeTeste(t *testing.T, corpoTexto string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	xml := `<w:document><w:body><w:p><w:r><w:t>` + corpoTexto + `</w:t></w:r></w:p></w:body></w:document>`
	if _, err := w.Write([]byte(xml)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// uploadTemplate espelha (a *testApp) upload, só que contra
// /api/document-templates — ver documento_handler_test.go pro
// comentário sobre por que multipart de verdade em vez de montar a
// requisição na mão.
func (a *testApp) uploadTemplate(t *testing.T, token string, campos map[string]string, nomeArquivo string, conteudo []byte) (status int, data map[string]any) {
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

	req := httptest.NewRequest(http.MethodPost, "/api/document-templates", &buf)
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

func TestDocumentTemplateHTTP_UploadListarGerarExcluir(t *testing.T) {
	app := newTestApp(t)
	_, tokenRH := app.criarUsuario(t, "RH Templates", "MAT-RH-TPL", "cpf-rh-tpl", "SenhaForte@123", models.RoleRH)
	_, tokenSecretaria := app.criarUsuario(t, "Secretaria Templates", "MAT-SEC-TPL", "cpf-sec-tpl", "SenhaForte@123", models.RoleSecretaria)

	setorID, err := app.setores.Create(context.Background(), "Setor de Teste de Template", nil)
	if err != nil {
		t.Fatal(err)
	}
	cpfFuncionario := cpfValidoDeTeste("111222330")
	funcionarioID, err := app.funcionarios.Create(context.Background(), &models.Funcionario{
		Nome: "Funcionario Para Template", Status: "ativo", CPF: cpfFuncionario,
		Cargo: strPtr("Analista"), SetorID: &setorID,
	})
	if err != nil {
		t.Fatal(err)
	}

	docx := docxDeTeste(t, "Prezado(a) {{nome}}, CPF {{cpf}}, lotado(a) em {{setor}}, cargo {{cargo}}. Campo desconhecido: {{campo_que_nao_existe}}.")
	var templateID float64

	t.Run("upload — secretaria não pode", func(t *testing.T) {
		status, _ := app.uploadTemplate(t, tokenSecretaria, map[string]string{"nome": "Declaração"}, "modelo.docx", docx)
		if status != http.StatusForbidden {
			t.Errorf("status = %d, want 403", status)
		}
	})

	t.Run("upload — rh pode", func(t *testing.T) {
		status, data := app.uploadTemplate(t, tokenRH, map[string]string{"nome": "Declaração de Vínculo", "tipo": "declaracao"}, "modelo.docx", docx)
		if status != http.StatusCreated {
			t.Fatalf("status = %d, want 201: %+v", status, data)
		}
		inner := data["data"].(map[string]any)
		templateID = inner["id"].(float64)
		if inner["tipo"] != "declaracao" {
			t.Errorf("tipo = %v, want \"declaracao\"", inner["tipo"])
		}
		if _, temConteudo := inner["conteudo"]; temConteudo {
			t.Error("resposta do upload não deveria expor o campo conteudo (binário)")
		}
	})

	t.Run("upload — arquivo que não é .docx dá 400", func(t *testing.T) {
		status, _ := app.uploadTemplate(t, tokenRH, map[string]string{"nome": "Inválido"}, "modelo.pdf", []byte("nao e um docx"))
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", status)
		}
	})

	t.Run("upload — docx corrompido (zip inválido) dá 400", func(t *testing.T) {
		status, _ := app.uploadTemplate(t, tokenRH, map[string]string{"nome": "Corrompido"}, "modelo.docx", []byte("nao e um zip valido"))
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", status)
		}
	})

	t.Run("listar — leitura livre, secretaria consegue", func(t *testing.T) {
		status, data := app.doJSON(t, http.MethodGet, "/api/document-templates", tokenSecretaria, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200: %+v", status, data)
		}
		items := data["data"].([]any)
		if len(items) != 1 {
			t.Fatalf("len(items) = %d, want 1", len(items))
		}
	})

	t.Run("gerar — funcionário, secretaria consegue (leitura livre)", func(t *testing.T) {
		path := fmt.Sprintf("/api/document-templates/%s/gerar?tipo_pessoa=funcionario&pessoa_id=%d", itoa(templateID), funcionarioID)
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+tokenSecretaria)
		rec := httptest.NewRecorder()
		app.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
		}

		gerado := rec.Body.Bytes()
		zr, err := zip.NewReader(bytes.NewReader(gerado), int64(len(gerado)))
		if err != nil {
			t.Fatalf("documento gerado não é um .docx (zip) válido: %v", err)
		}
		var documentXML string
		for _, f := range zr.File {
			if f.Name == "word/document.xml" {
				rc, _ := f.Open()
				var b bytes.Buffer
				b.ReadFrom(rc)
				rc.Close()
				documentXML = b.String()
			}
		}
		for _, esperado := range []string{"Funcionario Para Template", "Analista", "Setor de Teste de Template"} {
			if !bytes.Contains([]byte(documentXML), []byte(esperado)) {
				t.Errorf("documento gerado não contém %q — xml: %s", esperado, documentXML)
			}
		}
		// CPF entra no documento (decisão de produto: diferente da
		// Frequência, que nunca inclui CPF — ver BACKLOG.md).
		cpfFormatado := cpfFuncionario[0:3] + "." + cpfFuncionario[3:6] + "." + cpfFuncionario[6:9] + "-" + cpfFuncionario[9:11]
		if !bytes.Contains([]byte(documentXML), []byte(cpfFormatado)) {
			t.Errorf("documento gerado deveria conter o CPF formatado %q — xml: %s", cpfFormatado, documentXML)
		}
		// Placeholder sem correspondência continua intacto (não vira
		// espaço em branco silencioso).
		if !bytes.Contains([]byte(documentXML), []byte("{{campo_que_nao_existe}}")) {
			t.Errorf("placeholder desconhecido deveria continuar intacto no documento gerado — xml: %s", documentXML)
		}
	})

	t.Run("gerar — pessoa inexistente dá 404", func(t *testing.T) {
		path := fmt.Sprintf("/api/document-templates/%s/gerar?tipo_pessoa=funcionario&pessoa_id=999999", itoa(templateID))
		status, _ := app.doJSON(t, http.MethodGet, path, tokenRH, nil)
		if status != http.StatusNotFound {
			t.Errorf("status = %d, want 404", status)
		}
	})

	t.Run("gerar — tipo_pessoa inválido dá 400", func(t *testing.T) {
		path := fmt.Sprintf("/api/document-templates/%s/gerar?tipo_pessoa=algo_invalido&pessoa_id=%d", itoa(templateID), funcionarioID)
		status, _ := app.doJSON(t, http.MethodGet, path, tokenRH, nil)
		if status != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", status)
		}
	})

	t.Run("gerar — template inexistente dá 404", func(t *testing.T) {
		path := fmt.Sprintf("/api/document-templates/999999/gerar?tipo_pessoa=funcionario&pessoa_id=%d", funcionarioID)
		status, _ := app.doJSON(t, http.MethodGet, path, tokenRH, nil)
		if status != http.StatusNotFound {
			t.Errorf("status = %d, want 404", status)
		}
	})

	t.Run("excluir — secretaria não pode", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodDelete, "/api/document-templates/"+itoa(templateID), tokenSecretaria, nil)
		if status != http.StatusForbidden {
			t.Errorf("status = %d, want 403", status)
		}
	})

	t.Run("excluir — rh pode, e some da listagem", func(t *testing.T) {
		status, _ := app.doJSON(t, http.MethodDelete, "/api/document-templates/"+itoa(templateID), tokenRH, nil)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		_, data := app.doJSON(t, http.MethodGet, "/api/document-templates", tokenRH, nil)
		if len(data["data"].([]any)) != 0 {
			t.Error("template excluído não deveria mais aparecer na listagem")
		}
	})
}

func TestDocumentTemplateHTTP_GerarParaEstagiario(t *testing.T) {
	app := newTestApp(t)
	_, tokenRH := app.criarUsuario(t, "RH Templates Estagiario", "MAT-RH-TPL-EST", "cpf-rh-tpl-est", "SenhaForte@123", models.RoleRH)

	cpfEstagiario := cpfValidoDeTeste("444555660")
	estagiarioID, err := app.estagiarios.Create(context.Background(), &models.Estagiario{
		Nome: "Estagiario Para Template", Status: "ativo", CPF: cpfEstagiario, Curso: strPtr("Ciência da Computação"),
	})
	if err != nil {
		t.Fatal(err)
	}

	docx := docxDeTeste(t, "{{nome}} - {{curso}}")
	_, data := app.uploadTemplate(t, tokenRH, map[string]string{"nome": "Declaração Estágio"}, "modelo.docx", docx)
	templateID := data["data"].(map[string]any)["id"].(float64)

	path := fmt.Sprintf("/api/document-templates/%s/gerar?tipo_pessoa=estagiario&pessoa_id=%d", itoa(templateID), estagiarioID)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+tokenRH)
	rec := httptest.NewRecorder()
	app.router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(documentXMLDe(t, rec.Body.Bytes()), []byte("Ciência da Computação")) {
		t.Errorf("documento gerado deveria conter o curso do estagiário")
	}
}

// Cobre a lógica nova motivada pela Ficha Funcional real (18/08/2026):
// hierarquia de setor (Executiva/Pasta = raiz da cadeia setor_pai_id) e
// as 5 linhas fixas de beneficiários (preenchidas parcialmente aqui, de
// propósito, pra confirmar que as linhas sem beneficiário ficam
// EM BRANCO — não sobra "{{beneficiario3_nome}}" literal no documento).
func TestDocumentTemplateHTTP_GerarFichaFuncional_HierarquiaESetorEBeneficiarios(t *testing.T) {
	app := newTestApp(t)
	_, tokenRH := app.criarUsuario(t, "RH Ficha Funcional", "MAT-RH-FICHA", "cpf-rh-ficha", "SenhaForte@123", models.RoleRH)

	ctx := context.Background()
	secexID, err := app.setores.Create(ctx, "SECEX", nil)
	if err != nil {
		t.Fatal(err)
	}
	deadmID, err := app.setores.Create(ctx, "DEADM", &secexID)
	if err != nil {
		t.Fatal(err)
	}
	gtiID, err := app.setores.Create(ctx, "GTI", &deadmID)
	if err != nil {
		t.Fatal(err)
	}

	grauInstrucao := "superior_completo"
	vinculo := "comissionado"
	cpf := cpfValidoDeTeste("777888990")
	funcionarioID, err := app.funcionarios.Create(ctx, &models.Funcionario{
		Nome: "Servidor Ficha Funcional", Status: "ativo", CPF: cpf,
		SetorID: &gtiID, Vinculo: &vinculo, PCD: true, GrauInstrucao: &grauInstrucao,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Nomes escolhidos de propósito em ordem alfabética — BeneficiarioRepository.
	// ListByFuncionario ordena por nome (mesmo padrão do resto do sistema),
	// não por ordem de cadastro.
	for _, nome := range []string{"Filho Alfa", "Filho Beta"} {
		if _, err := app.beneficiarios.Create(ctx, &models.Beneficiario{FuncionarioID: funcionarioID, Nome: nome}); err != nil {
			t.Fatal(err)
		}
	}

	docx := docxDeTeste(t, "{{nome}} | executiva:{{executiva_pasta}} | setor:{{setor}} | pcd:{{pcd}} | vinc:{{vinculo}} | grau:{{grau_instrucao}} | "+
		"b1:{{beneficiario1_nome}} | b2:{{beneficiario2_nome}} | b3-vazio:[{{beneficiario3_nome}}]")
	_, data := app.uploadTemplate(t, tokenRH, map[string]string{"nome": "Ficha Funcional"}, "modelo.docx", docx)
	templateID := data["data"].(map[string]any)["id"].(float64)

	path := fmt.Sprintf("/api/document-templates/%s/gerar?tipo_pessoa=funcionario&pessoa_id=%d", itoa(templateID), funcionarioID)
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+tokenRH)
	rec := httptest.NewRecorder()
	app.router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	got := string(documentXMLDe(t, rec.Body.Bytes()))
	for _, esperado := range []string{
		"executiva:SECEX", // raiz da cadeia GTI -> DEADM -> SECEX
		"setor:GTI",
		"pcd:Sim",
		"vinc:Em Comissão",
		"grau:Superior Completo",
		"b1:Filho Alfa",
		"b2:Filho Beta",
		"b3-vazio:[]", // sem terceiro beneficiário: linha em branco, não "{{...}}" literal
	} {
		if !strings.Contains(got, esperado) {
			t.Errorf("documento gerado não contém %q — xml: %s", esperado, got)
		}
	}
}

// documentXMLDe descompacta um .docx (o corpo da resposta é o ZIP
// binário — comprimido, então uma busca de substring direta nos bytes
// crus não encontra texto nenhum) e devolve o word/document.xml.
func documentXMLDe(t *testing.T, docx []byte) []byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		t.Fatalf("resposta não é um .docx (zip) válido: %v", err)
	}
	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("abrindo word/document.xml: %v", err)
		}
		defer rc.Close()
		var b bytes.Buffer
		if _, err := b.ReadFrom(rc); err != nil {
			t.Fatalf("lendo word/document.xml: %v", err)
		}
		return b.Bytes()
	}
	t.Fatal("word/document.xml não encontrado no .docx gerado")
	return nil
}

func strPtr(s string) *string { return &s }
