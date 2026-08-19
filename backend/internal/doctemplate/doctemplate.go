// Package doctemplate substitui placeholders {{campo}} em templates .docx
// (Word) pelos dados de um funcionário/estagiário, sem tocar em nenhuma
// outra parte do documento (formatação, imagens, cabeçalho, rodapé,
// timbrado) — só o texto dos placeholders encontrados muda.
//
// Um .docx é um ZIP de arquivos XML (OOXML). O texto visível fica em
// elementos <w:t> dentro de word/document.xml, mas o Word frequentemente
// QUEBRA um único trecho de texto visível em vários <w:t> — geralmente
// por causa de correção ortográfica/autocorreção, ou porque a pessoa que
// criou o template editou o texto em momentos diferentes (ex.:
// "{{no" numa run, "me}}" na run seguinte, cada uma com sua própria
// marcação de formatação por baixo). Se a busca por placeholder olhasse
// só um <w:t> de cada vez, boa parte dos placeholders reais nunca seria
// encontrada — problema real e documentado em qualquer ferramenta de
// templating de .docx, não hipotético.
//
// Estratégia: concatenar o texto de todos os <w:t> em sequência numa
// única string "achatada" e buscar {{campo}} nela (que pode atravessar
// vários <w:t> originais); depois, reescrever só o conteúdo desses <w:t>
// afetados — a run onde o placeholder COMEÇA recebe o valor substituído
// inteiro, as demais runs que ele atravessa ficam com essa parte vazia.
// Nenhuma tag XML é criada, movida ou removida — só o texto dentro de
// <w:t> já existentes muda, então formatação/estilo de cada run continua
// exatamente onde estava.
package doctemplate

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
)

// documentXMLPath é o arquivo, dentro do .docx, que contém o corpo do
// documento — cabeçalho/rodapé/notas de rodapé ficam em arquivos
// separados (header1.xml etc.) e não são tocados por este pacote
// (limitação conhecida: um placeholder dentro de cabeçalho/rodapé não é
// substituído).
const documentXMLPath = "word/document.xml"

// wtRegex casa <w:t>, <w:t/> e <w:t algumAtributo="...">...</w:t> — mas
// NÃO <w:tbl>, <w:tab/>, <w:tc>, <w:tr>, <w:trPr> etc. (todos começam com
// "w:t" seguido de mais uma letra, não de espaço/">"/"/>" — o grupo
// opcional `(\s[^>]*)?` só casa atributos que comecem com espaço,
// exatamente como XML válido exige, o que barra essas outras tags de
// propósito). (?s) faz "." também casar quebra de linha, por segurança —
// o XML de um .docx normalmente vem numa linha só.
var wtRegex = regexp.MustCompile(`(?s)<w:t(\s[^>]*)?(?:/>|>(.*?)</w:t>)`)

// placeholderRegex casa {{campo}} (espaços opcionais dentro das chaves),
// aplicado sobre o texto ACHATADO — ver comentário do pacote.
var placeholderRegex = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)

// Resultado de uma geração.
type Resultado struct {
	Documento []byte
	// PlaceholdersNaoResolvidos lista (sem duplicar) todo {{campo}}
	// presente no template sem correspondência em `valores` — o
	// documento final mantém esses trechos EXATAMENTE como estavam no
	// template (não apaga, não deixa em branco), pra quem gerou o
	// documento perceber o problema em vez de receber um espaço vazio
	// sem explicação.
	PlaceholdersNaoResolvidos []string
}

// run é um <w:t>...</w:t> (ou <w:t/>) já localizado no XML original.
type run struct {
	xmlStart, xmlEnd int    // posição do elemento inteiro no XML original
	attrs            string // atributos originais do <w:t> (ex.: ` xml:space="preserve"`)
	text             string // conteúdo de texto original (cru, sem decodificar entidades)
	flatStart        int    // posição inicial deste texto na string achatada
}

// edit é uma substituição resolvida, em coordenadas do texto achatado.
type edit struct {
	start, end  int
	replacement string
}

// Gerar abre templateBytes como .docx, substitui todo {{campo}} conhecido
// (chaves de `valores` em minúsculo, comparação case-insensitive) e
// devolve o novo .docx pronto.
func Gerar(templateBytes []byte, valores map[string]string) (*Resultado, error) {
	zr, err := zip.NewReader(bytes.NewReader(templateBytes), int64(len(templateBytes)))
	if err != nil {
		return nil, fmt.Errorf("doctemplate: arquivo não é um .docx válido: %w", err)
	}

	documentXML, err := lerArquivoDoZip(zr, documentXMLPath)
	if err != nil {
		return nil, err
	}

	novoXML, naoResolvidos, err := substituirPlaceholders(string(documentXML), valores)
	if err != nil {
		return nil, err
	}

	saida, err := reempacotar(zr, documentXMLPath, novoXML)
	if err != nil {
		return nil, err
	}

	return &Resultado{Documento: saida, PlaceholdersNaoResolvidos: naoResolvidos}, nil
}

func lerArquivoDoZip(zr *zip.Reader, nome string) ([]byte, error) {
	for _, f := range zr.File {
		if f.Name != nome {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("doctemplate: abrindo %s: %w", nome, err)
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			return nil, fmt.Errorf("doctemplate: lendo %s: %w", nome, err)
		}
		return data, nil
	}
	return nil, fmt.Errorf("doctemplate: %s não encontrado — arquivo não parece ser um .docx do Word", nome)
}

// substituirPlaceholders localiza todos os <w:t> do XML, monta o texto
// achatado, resolve os placeholders encontrados nele e devolve o XML
// reescrito (só o conteúdo dos <w:t> afetados muda).
func substituirPlaceholders(xml string, valores map[string]string) (string, []string, error) {
	matches := wtRegex.FindAllStringSubmatchIndex(xml, -1)
	runs := make([]run, 0, len(matches))
	var flat strings.Builder

	for _, m := range matches {
		// m: [fullStart, fullEnd, attrsStart, attrsEnd, textStart, textEnd]
		r := run{xmlStart: m[0], xmlEnd: m[1], flatStart: flat.Len()}
		if m[2] != -1 {
			r.attrs = xml[m[2]:m[3]]
		}
		if m[4] != -1 {
			r.text = xml[m[4]:m[5]]
		}
		flat.WriteString(r.text)
		runs = append(runs, r)
	}
	flatText := flat.String()

	edits, naoResolvidos := resolverPlaceholders(flatText, valores)

	novoXML := reescreverRuns(xml, runs, edits)
	return novoXML, naoResolvidos, nil
}

// resolverPlaceholders busca {{campo}} no texto achatado e resolve cada
// um contra `valores` (chaves comparadas em minúsculo). Placeholders sem
// valor conhecido não geram edit (o texto original permanece intacto) e
// entram em `naoResolvidos` — sem duplicar.
func resolverPlaceholders(flatText string, valores map[string]string) ([]edit, []string) {
	matches := placeholderRegex.FindAllStringSubmatchIndex(flatText, -1)
	edits := make([]edit, 0, len(matches))
	vistos := map[string]bool{}
	var naoResolvidos []string

	for _, m := range matches {
		campo := strings.ToLower(flatText[m[2]:m[3]])
		valor, ok := valores[campo]
		if !ok {
			if !vistos[campo] {
				vistos[campo] = true
				naoResolvidos = append(naoResolvidos, campo)
			}
			continue
		}
		edits = append(edits, edit{start: m[0], end: m[1], replacement: valor})
	}

	sort.Slice(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	return edits, naoResolvidos
}

// reescreverRuns reconstrói o XML original, run por run: trechos fora de
// qualquer <w:t> passam direto (cópia byte a byte); cada <w:t> é
// reconstruído com base em quais edits (se algum) sobrepõem sua faixa no
// texto achatado. Um edit só é "escrito" na run onde ele COMEÇA — runs
// seguintes que o mesmo edit atravessa só têm essa parte removida, sem
// repetir o valor.
func reescreverRuns(xml string, runs []run, edits []edit) string {
	var out strings.Builder
	lastXMLEnd := 0

	for _, r := range runs {
		out.WriteString(xml[lastXMLEnd:r.xmlStart])
		out.WriteString(reescreverRun(r, edits))
		lastXMLEnd = r.xmlEnd
	}
	out.WriteString(xml[lastXMLEnd:])
	return out.String()
}

func reescreverRun(r run, edits []edit) string {
	runStart, runEnd := r.flatStart, r.flatStart+len(r.text)

	var novoTexto strings.Builder
	cursor := runStart
	alterado := false

	for _, e := range edits {
		if e.end <= runStart || e.start >= runEnd {
			continue // este edit não toca esta run
		}
		alterado = true

		segStart := e.start
		if segStart < runStart {
			segStart = runStart
		}
		if segStart > cursor {
			novoTexto.WriteString(r.text[cursor-runStart : segStart-runStart])
			cursor = segStart
		}

		// Só escreve o valor substituído na run onde o placeholder
		// COMEÇA de verdade — se e.start < runStart, essa run é só uma
		// continuação de um placeholder que já foi escrito antes.
		if e.start >= runStart {
			novoTexto.WriteString(e.replacement)
		}

		segEnd := e.end
		if segEnd > runEnd {
			segEnd = runEnd
		}
		if segEnd > cursor {
			cursor = segEnd
		}
	}

	if !alterado {
		return "<w:t" + r.attrs + ">" + r.text + "</w:t>"
	}
	if cursor < runEnd {
		novoTexto.WriteString(r.text[cursor-runStart:])
	}

	attrs := r.attrs
	texto := novoTexto.String()
	// xml:space="preserve" evita que o Word/Office colapse espaços nas
	// bordas do valor substituído (ex.: "Prezado(a) " + nome + ",") — só
	// adiciona se a run não já tiver esse atributo.
	if texto != strings.TrimSpace(texto) && !strings.Contains(attrs, "xml:space") {
		attrs += ` xml:space="preserve"`
	}
	return "<w:t" + attrs + ">" + escaparXML(texto) + "</w:t>"
}

var xmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// escaparXML escapa só o que é estritamente necessário em texto (não
// atributo) de XML — os valores substituídos (nome, cargo, CPF
// formatado, data) na prática nunca têm esses caracteres, mas escapar
// continua sendo a coisa certa a fazer com dado vindo do banco.
func escaparXML(s string) string {
	return xmlEscaper.Replace(s)
}

// reempacotar copia todo o conteúdo do .docx original pra um novo ZIP,
// trocando só o arquivo em `caminhoAlterado` pelo `novoConteudo` — todo o
// resto (imagens, estilos, cabeçalho, rodapé, timbrado, tema) é copiado
// byte a byte, preservando o método de compressão original.
func reempacotar(zr *zip.Reader, caminhoAlterado string, novoConteudo string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	for _, f := range zr.File {
		// Cópia do FileHeader, não o original: zip.Writer.CreateHeader
		// MUTA o *zip.FileHeader que recebe de propósito — normaliza
		// CreatorVersion/flags de UTF-8 e, se Modified estiver
		// preenchido (verdade pra qualquer entrada lida de um .docx
		// real), ANEXA bytes novos em fh.Extra (timestamp estendido) —
		// confirmado lendo o source de CreateHeader em archive/zip da
		// stdlib. Passar &f.FileHeader direto corrompe os metadados que
		// f.Open() usa mais abaixo pra validar o checksum do arquivo
		// FONTE, derrubando com "zip: checksum error" ao copiar.
		// Achado testando contra um .docx real de verdade — os fixtures
		// sintéticos deste pacote (gerados via zip.Writer do próprio Go)
		// não reproduzem isso de forma confiável, então a correção foi
		// validada manualmente reempacotando o arquivo real que expôs o
		// problema, não só pelos testes automatizados deste pacote.
		hdr := f.FileHeader
		w, err := zw.CreateHeader(&hdr)
		if err != nil {
			return nil, fmt.Errorf("doctemplate: recriando %s no zip de saída: %w", f.Name, err)
		}
		if f.Name == caminhoAlterado {
			if _, err := w.Write([]byte(novoConteudo)); err != nil {
				return nil, fmt.Errorf("doctemplate: escrevendo %s alterado: %w", f.Name, err)
			}
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("doctemplate: abrindo %s pra copiar: %w", f.Name, err)
		}
		if _, err := io.Copy(w, rc); err != nil {
			rc.Close()
			return nil, fmt.Errorf("doctemplate: copiando %s: %w", f.Name, err)
		}
		rc.Close()
	}

	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("doctemplate: fechando zip de saída: %w", err)
	}
	return buf.Bytes(), nil
}
