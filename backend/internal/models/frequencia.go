package models

import "time"

// Feriado é um feriado (ou ponto facultativo) municipal/estadual — usado
// pelo cálculo de dias úteis da folha de frequência (ver
// internal/frequencia). Nenhum campo sensível.
type Feriado struct {
	ID               int64  `json:"id" db:"id"`
	Estado           string `json:"estado" db:"estado"`
	Data             *Date  `json:"data" db:"data"`
	Descricao        string `json:"descricao" db:"descricao"`
	PontoFacultativo bool   `json:"ponto_facultativo" db:"ponto_facultativo"`
}

// ArquivoPDF registra a geração de uma folha de frequência individual —
// só o caminho no disco, nunca o conteúdo do PDF em si na tabela (ver
// ARQUIVOS_DIR na config e internal/frequencia/storage.go).
type ArquivoPDF struct {
	ID            int64     `json:"id" db:"id"`
	FuncionarioID int64     `json:"funcionario_id" db:"funcionario_id"`
	CaminhoPDF    string    `json:"caminho_pdf" db:"caminho_pdf"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// ArquivoPDFEstagiario espelha ArquivoPDF, mas para folhas de estagiário —
// tabela própria (`arquivos_pdf_estagiario`) em vez de reaproveitar
// `arquivos_pdf`, que tem `funcionario_id NOT NULL` com FK própria (ver
// migrations/000006_arquivos_pdf_estagiario).
type ArquivoPDFEstagiario struct {
	ID           int64     `json:"id" db:"id"`
	EstagiarioID int64     `json:"estagiario_id" db:"estagiario_id"`
	CaminhoPDF   string    `json:"caminho_pdf" db:"caminho_pdf"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// ArquivoZip registra um lote de folhas de frequência de um setor inteiro,
// empacotadas num único ZIP pra download.
type ArquivoZip struct {
	ID         int64     `json:"id" db:"id"`
	Mes        string    `json:"mes" db:"mes"`
	Ano        *string   `json:"ano,omitempty" db:"ano"`
	Setor      *string   `json:"setor,omitempty" db:"setor"`
	Tipo       *string   `json:"tipo,omitempty" db:"tipo"`
	Nome       *string   `json:"nome,omitempty" db:"nome"`
	CaminhoZip string    `json:"caminho_zip" db:"caminho_zip"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}
