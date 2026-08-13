package models

import "time"

// Status possíveis de um documento — nunca é apagado de verdade (mesma
// filosofia de soft-delete de funcionários/estagiários): "removido" só
// marca o registro, o arquivo continua em disco.
const (
	StatusDocumentoAtivo     = "ativo"
	StatusDocumentoArquivado = "arquivado"
	StatusDocumentoRemovido  = "removido"
)

// Documento é um arquivo anexado a um funcionário OU estagiário (nunca os
// dois — ver CHECK chk_documentos_dono no schema). Nenhum campo aqui é
// criptografado: nome do arquivo e tipo de documento não entram na mesma
// categoria de CPF/dados bancários, e o conteúdo em si nunca passa pelo
// MySQL (fica em disco, ver internal/documentos.Storage).
type Documento struct {
	ID             int64   `json:"id" db:"id"`
	NomeOriginal   string  `json:"nome_original" db:"nome_original"`
	NomeArmazenado string  `json:"-" db:"nome_armazenado"` // nunca exposto — é só o nome físico em disco
	CaminhoArquivo string  `json:"-" db:"caminho_arquivo"` // idem — detalhe interno de storage
	ChecksumSHA256 *string `json:"checksum_sha256,omitempty" db:"checksum_sha256"`
	TamanhoBytes   *int64  `json:"tamanho_bytes,omitempty" db:"tamanho_bytes"`
	TipoDocumento  *string `json:"tipo_documento,omitempty" db:"tipo_documento"`
	FuncionarioID  *int64  `json:"funcionario_id,omitempty" db:"funcionario_id"`
	EstagiarioID   *int64  `json:"estagiario_id,omitempty" db:"estagiario_id"`
	Status         string  `json:"status" db:"status"`
	EnviadoPor     *int64  `json:"enviado_por,omitempty" db:"enviado_por"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
