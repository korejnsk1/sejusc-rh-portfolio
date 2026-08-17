package frequencia

import (
	"bytes"
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

// timbradoJPG é o papel timbrado vertical de exemplo (troque pelo do seu órgão) (fornecido pelo usuário — ver conversa; substitui uma versão
// mais antiga que só existia embutida num template .docx legado).
// Embutido no binário (não lido do disco em runtime) pra não depender de
// nenhum arquivo externo estar presente no container.
//
//go:embed assets/timbrado_vertical.jpg
var timbradoJPG []byte

// FuncionarioInfo é o subconjunto de dados de um funcionário que aparece
// na folha — deliberadamente SEM CPF nem qualquer outro campo
// criptografado. O PDF gerado fica em disco (fora do banco criptografado)
// e pode ser impresso/compartilhado fisicamente; matrícula já é
// identificador suficiente numa folha de ponto, como em qualquer
// repartição pública, então não há motivo pra expor CPF nela.
type FuncionarioInfo struct {
	Nome              string
	Matricula         string
	Cargo             string
	Funcao            string
	SecretariaLotacao string
	HorarioEntrada    string // "HH:MM", já formatado (ver FormatarHorario)
	HorarioSaida      string
}

// FormatarHorario normaliza um valor de coluna TIME do MySQL ("08:00:00",
// devolvido como string pelo driver — só DATE/DATETIME/TIMESTAMP viram
// time.Time com parseTime=true) pro formato "HH:MM" exibido na folha.
func FormatarHorario(raw *string) string {
	if raw == nil || *raw == "" {
		return ""
	}
	if t, err := time.Parse("15:04:05", *raw); err == nil {
		return t.Format("15:04")
	}
	return *raw
}

var meses = [...]string{"", "Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho",
	"Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro"}

// corFundoEspecial é o mesmo verde claro (C5E0B4 em hex) usado no
// template oficial do V3 pra marcar sábado/domingo/feriado/ponto
// facultativo.
const (
	corFundoR, corFundoG, corFundoB = 197, 224, 180

	margemEsq, margemDir = 15.0, 15.0
	// topoConteudo/baseConteudo deixam espaço pro timbrado (logo no topo,
	// endereço/rodapé embaixo). Medido por análise de pixel do JPG
	// (1448x2048): a área livre real vai de ~26.5mm a ~266.8mm — estas
	// constantes ficam com ~3-5mm de folga pra dentro dessa faixa, não
	// coladas nela. O documento inteiro (cabeçalho + tabela de até 31
	// dias) precisa caber numa página só — ver o orçamento de altura no
	// comentário de GerarFolhaFrequencia.
	topoConteudo = 30.0
	baseConteudo = 262.0
)

// GerarFolhaFrequencia monta o PDF individual de um funcionário para um
// mês/ano, no layout do documento oficial usado pela SEJUSC — timbrado
// completo, grade Matutino/Vespertino (entrada, assinatura, saída,
// assinatura, duas vezes — reflete o intervalo de almoço), com uma linha
// por dia do mês. Retorna os bytes do PDF prontos pra salvar em disco ou
// servir direto numa resposta HTTP.
//
// Tem que caber numa página só, mesmo em mês de 31 dias — orçamento de
// altura dentro da faixa livre (232mm, de topoConteudo a baseConteudo):
// cabeçalho de informações ~40mm + cabeçalho da tabela ~9mm + 31 linhas
// de dia a 5.2mm ~161mm = ~210mm, sobrando margem pro rodapé de texto.
// Se um dia isso não couber (ex.: fonte maior), desenharCabecalhoTabela
// tem uma quebra de página de segurança, mas o objetivo é nunca precisar
// dela.
func GerarFolhaFrequencia(info FuncionarioInfo, ano, mes int, dias []Dia) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margemEsq, topoConteudo, margemDir)
	pdf.SetAutoPageBreak(false, 0)                      // paginação manual — precisa redesenhar o timbrado a cada página
	tr := pdf.UnicodeTranslatorFromDescriptor("cp1252") // cobre acentuação do português

	imgName := "timbrado"
	pdf.RegisterImageOptionsReader(imgName, fpdf.ImageOptions{ImageType: "JPG"}, bytes.NewReader(timbradoJPG))
	pdf.SetHeaderFunc(func() {
		pdf.ImageOptions(imgName, 0, 0, 210, 297, false, fpdf.ImageOptions{ImageType: "JPG"}, 0, "")
	})

	pdf.AddPage()
	desenharCabecalhoInfo(pdf, tr, info, ano, mes, dias)
	y := desenharCabecalhoTabela(pdf, tr, pdf.GetY())

	const rowH = 5.2
	for _, dia := range dias {
		if y+rowH > baseConteudo {
			pdf.AddPage()
			y = desenharCabecalhoTabela(pdf, tr, topoConteudo)
		}
		desenharLinhaDia(pdf, tr, dia, y, rowH)
		y += rowH
	}

	pdf.SetY(y + 4)
	pdf.SetX(margemEsq)
	pdf.SetFont("Helvetica", "", 7)
	pdf.CellFormat(0, 4, tr(fmt.Sprintf("Documento gerado em %s pelo sistema SEJUSC RH.", time.Now().Format("02/01/2006 15:04"))), "", 1, "L", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("frequencia: gerar PDF: %w", err)
	}
	return buf.Bytes(), nil
}

// colunas em mm: Dia + (Entrada, Assinatura, Saída, Assinatura) x2 (Matutino, Vespertino)
var colunasTabela = [9]float64{12, 16, 26, 16, 26, 16, 26, 16, 26} // soma = 180mm

func desenharCabecalhoInfo(pdf *fpdf.Fpdf, tr func(string) string, info FuncionarioInfo, ano, mes int, dias []Dia) {
	pdf.SetY(topoConteudo)
	pdf.SetX(margemEsq)

	pdf.SetFillColor(76, 175, 80)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(180, 6, tr("FREQUÊNCIA MENSAL"), "1", 1, "C", true, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.SetX(margemEsq)

	const alturaLinhaInfo = 5.0
	linha := func(pares ...[2]string) {
		pdf.SetX(margemEsq)
		larguraCampo := 180.0 / float64(len(pares))
		for _, par := range pares {
			pdf.SetFont("Helvetica", "B", 8)
			rotuloW := larguraCampo * 0.38
			pdf.CellFormat(rotuloW, alturaLinhaInfo, tr(par[0]), "1", 0, "L", false, 0, "")
			pdf.SetFont("Helvetica", "", 8)
			pdf.CellFormat(larguraCampo-rotuloW, alturaLinhaInfo, tr(par[1]), "1", 0, "L", false, 0, "")
		}
		pdf.Ln(alturaLinhaInfo)
		pdf.SetX(margemEsq)
	}

	linha([2]string{"Mês:", meses[mes]}, [2]string{"Ano:", fmt.Sprintf("%d", ano)})
	linha([2]string{"Departamento/Setor:", info.SecretariaLotacao})
	linha(
		[2]string{"Horário:", horarioResumo(info)},
		[2]string{"Entrada:", info.HorarioEntrada},
	)
	linha(
		[2]string{"Intervalo:", "01 hora"}, // fixo — mesmo valor usado no documento oficial, não há campo por funcionário pra isso
		[2]string{"Saída:", info.HorarioSaida},
	)

	// Nome | Matrícula | Cargo | Função — cabeçalho + valores, como no
	// template oficial (FUNÇÃO fica em branco lá; aqui preenchemos já que
	// temos o dado).
	larguras := [4]float64{63, 39, 39, 39}
	rotulos := [4]string{"Nome", "Matrícula", "Cargo", "Função"}
	valores := [4]string{info.Nome, orTraco(info.Matricula), orTraco(info.Cargo), orTraco(info.Funcao)}
	pdf.SetX(margemEsq)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetFillColor(240, 240, 240)
	for i, r := range rotulos {
		pdf.CellFormat(larguras[i], alturaLinhaInfo, tr(r), "1", 0, "C", true, 0, "")
	}
	pdf.Ln(alturaLinhaInfo)
	pdf.SetX(margemEsq)
	pdf.SetFont("Helvetica", "", 8)
	for i, v := range valores {
		pdf.CellFormat(larguras[i], alturaLinhaInfo, tr(v), "1", 0, "C", false, 0, "")
	}
	pdf.Ln(alturaLinhaInfo)

	pdf.SetX(margemEsq)
	pdf.SetFont("Helvetica", "", 7)
	pdf.CellFormat(180, 4, tr(fmt.Sprintf("Dias úteis no mês: %d", ContarDiasUteis(dias))), "", 1, "L", false, 0, "")
}

func horarioResumo(info FuncionarioInfo) string {
	if info.HorarioEntrada != "" && info.HorarioSaida != "" {
		return info.HorarioEntrada + " às " + info.HorarioSaida
	}
	return "-"
}

// desenharCabecalhoTabela desenha o cabeçalho de colunas (DIA | MATUTINO |
// VESPERTINO, com Entrada/Assinatura/Saída/Assinatura embaixo de cada) a
// partir de `y` (no topo da página, quando chamada depois de um AddPage
// automático; logo abaixo da grade de informações, na primeira página) e
// devolve o Y seguinte, de onde as linhas de dias começam.
func desenharCabecalhoTabela(pdf *fpdf.Fpdf, tr func(string) string, y float64) float64 {
	const alturaCabecalho = 4.5
	pdf.SetY(y)
	pdf.SetX(margemEsq)
	pdf.SetFillColor(230, 230, 230)
	pdf.SetFont("Helvetica", "B", 8)

	pdf.CellFormat(colunasTabela[0], alturaCabecalho, "", "1", 0, "C", true, 0, "")
	pdf.CellFormat(colunasTabela[1]+colunasTabela[2]+colunasTabela[3]+colunasTabela[4], alturaCabecalho, tr("MATUTINO"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(colunasTabela[5]+colunasTabela[6]+colunasTabela[7]+colunasTabela[8], alturaCabecalho, tr("VESPERTINO"), "1", 1, "C", true, 0, "")

	pdf.SetX(margemEsq)
	rotulos := [9]string{"Dia", "Entrada", "Assinatura", "Saída", "Assinatura", "Entrada", "Assinatura", "Saída", "Assinatura"}
	pdf.SetFont("Helvetica", "B", 7)
	for i, r := range rotulos {
		pdf.CellFormat(colunasTabela[i], alturaCabecalho, tr(r), "1", 0, "C", true, 0, "")
	}
	pdf.Ln(alturaCabecalho)
	return pdf.GetY()
}

func desenharLinhaDia(pdf *fpdf.Fpdf, tr func(string) string, dia Dia, y, rowH float64) {
	pdf.SetXY(margemEsq, y)
	especial := dia.Situacao != SituacaoUtil
	if especial {
		pdf.SetFillColor(corFundoR, corFundoG, corFundoB)
	}

	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(colunasTabela[0], rowH, fmt.Sprintf("%02d", dia.Data.Day()), "1", 0, "C", especial, 0, "")

	if especial {
		largura := colunasTabela[1] + colunasTabela[2] + colunasTabela[3] + colunasTabela[4] +
			colunasTabela[5] + colunasTabela[6] + colunasTabela[7] + colunasTabela[8]
		pdf.SetFont("Helvetica", "B", 7)
		pdf.CellFormat(largura, rowH, tr(situacaoLabel(dia.Situacao)), "1", 1, "C", true, 0, "")
		return
	}

	for i := 1; i < 9; i++ {
		pdf.CellFormat(colunasTabela[i], rowH, "", "1", 0, "C", false, 0, "")
	}
	pdf.Ln(rowH)
}

func situacaoLabel(s Situacao) string {
	switch s {
	case SituacaoSabado:
		return "SÁBADO"
	case SituacaoDomingo:
		return "DOMINGO"
	case SituacaoFeriado:
		return "FERIADO"
	case SituacaoPontoFacultativo:
		return "PONTO FACULTATIVO"
	case SituacaoRecesso: // só aparece na folha de estagiário, ver pdf_estagiario.go
		return "RECESSO"
	default:
		return ""
	}
}

func orTraco(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
