package validate

import (
	"fmt"
	"path/filepath"
	"strings"
)

// MaxDocumentoSizeBytes limita o upload de anexos — 10 MiB é generoso pro
// que este sistema precisa guardar (RG/CPF digitalizado, diploma,
// atestado, ofício), sem deixar alguém subir um arquivo enorme por engano
// e estourar o disco do volume `arquivos_data`.
const MaxDocumentoSizeBytes = 10 << 20 // 10 MiB

// extensoesDocumentoPermitidas restringe upload aos formatos que este
// sistema realmente precisa lidar. A checagem é só por extensão (não
// sniffa o conteúdo do arquivo) — mais simples e suficiente pro caso de
// uso (um funcionário de RH anexando um documento, não uma superfície
// pública de upload); se este endpoint algum dia virar exposto a usuários
// não confiáveis, vale reforçar com detecção de MIME real do conteúdo.
var extensoesDocumentoPermitidas = map[string]bool{
	".pdf":  true,
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".doc":  true,
	".docx": true,
}

// ExtensaoDocumento devolve a extensão em minúsculas (com o ponto, ex.:
// ".pdf") a partir de um nome de arquivo.
func ExtensaoDocumento(nomeArquivo string) string {
	return strings.ToLower(filepath.Ext(nomeArquivo))
}

// Documento valida extensão e tamanho de um upload, devolvendo uma
// mensagem pronta pra resposta HTTP (ou "" se válido).
func Documento(nomeArquivo string, tamanhoBytes int64) string {
	if tamanhoBytes > MaxDocumentoSizeBytes {
		return fmt.Sprintf("arquivo excede o tamanho máximo de %d MiB", MaxDocumentoSizeBytes/(1<<20))
	}
	ext := ExtensaoDocumento(nomeArquivo)
	if !extensoesDocumentoPermitidas[ext] {
		return "tipo de arquivo não permitido — use PDF, JPG, PNG, DOC ou DOCX"
	}
	return ""
}
