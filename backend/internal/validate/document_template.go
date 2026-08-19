package validate

import "fmt"

// MaxDocumentTemplateSizeBytes limita o upload de um MODELO de documento
// (.docx com placeholders) — bem menor que MaxDocumentoSizeBytes (anexos
// de funcionário, que incluem digitalizações/PDFs grandes): um template
// de declaração/atestado/ofício é texto formatado, poucas páginas.
const MaxDocumentTemplateSizeBytes = 5 << 20 // 5 MiB

// DocumentTemplate valida extensão (só .docx — é o único formato que
// internal/doctemplate sabe processar) e tamanho de um upload de
// template, devolvendo uma mensagem pronta pra resposta HTTP (ou "" se
// válido).
func DocumentTemplate(nomeArquivo string, tamanhoBytes int64) string {
	if tamanhoBytes > MaxDocumentTemplateSizeBytes {
		return fmt.Sprintf("arquivo excede o tamanho máximo de %d MiB", MaxDocumentTemplateSizeBytes/(1<<20))
	}
	if ExtensaoDocumento(nomeArquivo) != ".docx" {
		return "template precisa ser um arquivo .docx"
	}
	return ""
}
