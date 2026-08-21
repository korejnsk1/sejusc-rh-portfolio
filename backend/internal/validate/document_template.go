package validate

import "fmt"

// MaxDocumentTemplateSizeBytes limita o upload de um MODELO de documento
// (.docx com placeholders). Achado na prática (Ficha Funcional real,
// 18/08/2026): um template com fontes personalizadas EMBUTIDAS no .docx
// passa fácil de 4-5 MiB — o texto em si é pouco, mas cada fonte
// embutida (.odttf) pode passar de 1 MiB sozinha, e um documento pode
// embutir várias. 5 MiB (limite original, pensado só em "texto
// formatado, poucas páginas") rejeitava um caso real de uso; 20 MiB dá
// folga confortável sem abrir demais — segue restrito a admin/rh (ver
// router.go), não é upload público. `frontend/nginx.conf` precisa do
// mesmo valor em `client_max_body_size` (senão o proxy corta antes de
// chegar aqui, com 413 — já aconteceu).
const MaxDocumentTemplateSizeBytes = 20 << 20 // 20 MiB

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
