package frequencia

import (
	"archive/zip"
	"bytes"
	"fmt"
)

// ArquivoNoZip é um PDF individual a incluir no lote.
type ArquivoNoZip struct {
	NomeArquivo string // ex.: "Joana_Servidora.pdf" — só o nome, sem diretório
	Conteudo    []byte
}

// MontarZip empacota várias folhas de frequência num único .zip em
// memória. Não deduplica nome de arquivo — quem monta a lista (ver
// internal/handlers) é responsável por nomes únicos.
func MontarZip(arquivos []ArquivoNoZip) ([]byte, error) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)

	for _, a := range arquivos {
		f, err := w.Create(a.NomeArquivo)
		if err != nil {
			return nil, fmt.Errorf("frequencia: criar entrada no zip (%s): %w", a.NomeArquivo, err)
		}
		if _, err := f.Write(a.Conteudo); err != nil {
			return nil, fmt.Errorf("frequencia: escrever entrada no zip (%s): %w", a.NomeArquivo, err)
		}
	}

	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("frequencia: fechar zip: %w", err)
	}
	return buf.Bytes(), nil
}
