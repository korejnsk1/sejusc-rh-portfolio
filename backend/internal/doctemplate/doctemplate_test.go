package doctemplate

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

// montarDocx monta um .docx mínimo em memória: só o que este pacote
// realmente lê (word/document.xml) mais um arquivo qualquer, pra também
// confirmar que arquivos não tocados sobrevivem à reempacotagem intactos
// (imagens, estilos, tema, timbrado num template real).
func montarDocx(t *testing.T, documentXML string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	w, err := zw.Create(documentXMLPath)
	if err != nil {
		t.Fatalf("criando %s no docx de teste: %v", documentXMLPath, err)
	}
	if _, err := w.Write([]byte(documentXML)); err != nil {
		t.Fatalf("escrevendo %s no docx de teste: %v", documentXMLPath, err)
	}

	w2, err := zw.Create("word/styles.xml")
	if err != nil {
		t.Fatalf("criando styles.xml de teste: %v", err)
	}
	if _, err := w2.Write([]byte("<w:styles>conteudo-que-nao-deve-mudar</w:styles>")); err != nil {
		t.Fatalf("escrevendo styles.xml de teste: %v", err)
	}

	if err := zw.Close(); err != nil {
		t.Fatalf("fechando docx de teste: %v", err)
	}
	return buf.Bytes()
}


func lerDocumentXML(t *testing.T, docx []byte) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		t.Fatalf("docx gerado não é um zip válido: %v", err)
	}
	for _, f := range zr.File {
		if f.Name != documentXMLPath {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("abrindo %s do docx gerado: %v", documentXMLPath, err)
		}
		defer rc.Close()
		var out bytes.Buffer
		if _, err := out.ReadFrom(rc); err != nil {
			t.Fatalf("lendo %s do docx gerado: %v", documentXMLPath, err)
		}
		return out.String()
	}
	t.Fatalf("%s não encontrado no docx gerado", documentXMLPath)
	return ""
}

// textoVisivel extrai só o conteúdo de <w:t> em sequência (mesma lógica
// de "achatamento" do próprio pacote) — é o que o Word efetivamente
// mostra na tela, independente de quantas runs o texto está dividido.
// Comparar contra isso (em vez de buscar uma substring literal no XML) é
// o jeito certo de testar: texto pode legitimamente atravessar runs
// separadas (cada uma com sua formatação), como qualquer .docx real.
func textoVisivel(xml string) string {
	var out strings.Builder
	for _, m := range wtRegex.FindAllStringSubmatch(xml, -1) {
		out.WriteString(m[2])
	}
	return out.String()
}

func lerArquivo(t *testing.T, docx []byte, nome string) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		t.Fatalf("docx gerado não é um zip válido: %v", err)
	}
	for _, f := range zr.File {
		if f.Name != nome {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("abrindo %s: %v", nome, err)
		}
		defer rc.Close()
		var out bytes.Buffer
		if _, err := out.ReadFrom(rc); err != nil {
			t.Fatalf("lendo %s: %v", nome, err)
		}
		return out.String()
	}
	t.Fatalf("%s não encontrado no docx gerado", nome)
	return ""
}

func TestGerar_PlaceholderSimples(t *testing.T) {
	docx := montarDocx(t, `<w:document><w:body><w:p><w:r><w:t>Prezado(a) {{nome}},</w:t></w:r></w:p></w:body></w:document>`)

	resultado, err := Gerar(docx, map[string]string{"nome": "João Pereira"})
	if err != nil {
		t.Fatalf("Gerar: %v", err)
	}

	got := lerDocumentXML(t, resultado.Documento)
	if !strings.Contains(got, "Prezado(a) João Pereira,") {
		t.Errorf("esperava o placeholder substituído no document.xml, veio: %s", got)
	}
	if strings.Contains(got, "{{nome}}") {
		t.Errorf("placeholder {{nome}} não deveria sobrar no document.xml: %s", got)
	}
	if len(resultado.PlaceholdersNaoResolvidos) != 0 {
		t.Errorf("não esperava placeholders não resolvidos, veio: %v", resultado.PlaceholdersNaoResolvidos)
	}
}

// Reproduz o caso real que motivou a estratégia de texto achatado: o
// Word quebrou um único placeholder em duas runs (<w:t>) separadas.
func TestGerar_PlaceholderQuebradoEmDuasRuns(t *testing.T) {
	docx := montarDocx(t, `<w:document><w:body><w:p>`+
		`<w:r><w:t xml:space="preserve">Cargo: {{ca</w:t></w:r>`+
		`<w:r><w:t>rgo}}.</w:t></w:r>`+
		`</w:p></w:body></w:document>`)

	resultado, err := Gerar(docx, map[string]string{"cargo": "Analista de Sistemas"})
	if err != nil {
		t.Fatalf("Gerar: %v", err)
	}

	got := lerDocumentXML(t, resultado.Documento)
	if visivel := textoVisivel(got); visivel != "Cargo: Analista de Sistemas." {
		t.Errorf("esperava \"Cargo: Analista de Sistemas.\" como texto visível, veio %q (xml: %s)", visivel, got)
	}
	// A run onde o placeholder terminava não deve ter sobrado com lixo
	// (ex.: "rgo}}." duplicado ou não removido).
	if strings.Contains(got, "rgo}}") || strings.Contains(got, "{{ca") {
		t.Errorf("sobrou fragmento do placeholder quebrado no XML: %s", got)
	}
}

func TestGerar_PlaceholderNaoResolvidoFicaIntacto(t *testing.T) {
	docx := montarDocx(t, `<w:document><w:body><w:p><w:r><w:t>Setor: {{setor_desconhecido}}.</w:t></w:r></w:p></w:body></w:document>`)

	resultado, err := Gerar(docx, map[string]string{"nome": "João"})
	if err != nil {
		t.Fatalf("Gerar: %v", err)
	}

	got := lerDocumentXML(t, resultado.Documento)
	if !strings.Contains(got, "{{setor_desconhecido}}") {
		t.Errorf("placeholder sem valor conhecido deveria continuar intacto no XML, veio: %s", got)
	}
	if len(resultado.PlaceholdersNaoResolvidos) != 1 || resultado.PlaceholdersNaoResolvidos[0] != "setor_desconhecido" {
		t.Errorf("esperava [\"setor_desconhecido\"] em PlaceholdersNaoResolvidos, veio: %v", resultado.PlaceholdersNaoResolvidos)
	}
}

func TestGerar_TagsDeTabelaNaoSaoConfundidasComRunsDeTexto(t *testing.T) {
	// <w:tbl>, <w:tr>, <w:tc> começam com "w:t" mas NÃO são runs de
	// texto — se o regex fosse ganancioso demais, corromperia essas
	// tags. Confirma que sobrevivem intactas e que o texto real dentro
	// da tabela ainda é tratado normalmente.
	xml := `<w:document><w:body><w:tbl><w:tr><w:tc><w:p><w:r><w:t>{{nome}} na tabela</w:t></w:r></w:p></w:tc></w:tr></w:tbl></w:body></w:document>`
	docx := montarDocx(t, xml)

	resultado, err := Gerar(docx, map[string]string{"nome": "Maria"})
	if err != nil {
		t.Fatalf("Gerar: %v", err)
	}

	got := lerDocumentXML(t, resultado.Documento)
	if !strings.Contains(got, "<w:tbl>") || !strings.Contains(got, "<w:tr>") || !strings.Contains(got, "<w:tc>") {
		t.Errorf("tags de tabela foram corrompidas: %s", got)
	}
	if !strings.Contains(got, "Maria na tabela") {
		t.Errorf("texto dentro da tabela não foi substituído: %s", got)
	}
}

func TestGerar_ArquivosNaoTocadosSobrevivemIntactos(t *testing.T) {
	docx := montarDocx(t, `<w:document><w:body><w:p><w:r><w:t>{{nome}}</w:t></w:r></w:p></w:body></w:document>`)

	resultado, err := Gerar(docx, map[string]string{"nome": "Ana"})
	if err != nil {
		t.Fatalf("Gerar: %v", err)
	}

	styles := lerArquivo(t, resultado.Documento, "word/styles.xml")
	if styles != "<w:styles>conteudo-que-nao-deve-mudar</w:styles>" {
		t.Errorf("styles.xml foi alterado sem necessidade: %s", styles)
	}
}

func TestGerar_ComparacaoDeCampoIgnoraMaiusculas(t *testing.T) {
	docx := montarDocx(t, `<w:document><w:body><w:p><w:r><w:t>{{NOME}}</w:t></w:r></w:p></w:body></w:document>`)

	resultado, err := Gerar(docx, map[string]string{"nome": "Pedro"})
	if err != nil {
		t.Fatalf("Gerar: %v", err)
	}
	got := lerDocumentXML(t, resultado.Documento)
	if !strings.Contains(got, "Pedro") {
		t.Errorf("placeholder em maiúsculas deveria casar com a chave em minúsculas, veio: %s", got)
	}
}

func TestGerar_ArquivoInvalido(t *testing.T) {
	if _, err := Gerar([]byte("isto nao e um zip"), map[string]string{}); err == nil {
		t.Fatal("esperava erro para arquivo que não é um zip")
	}
}

func TestGerar_DocxSemDocumentXML(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("outro-arquivo.xml")
	_, _ = w.Write([]byte("<x/>"))
	_ = zw.Close()

	if _, err := Gerar(buf.Bytes(), map[string]string{}); err == nil {
		t.Fatal("esperava erro para docx sem word/document.xml")
	}
}
