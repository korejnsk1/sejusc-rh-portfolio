package frequencia

import (
	"bytes"
	"fmt"
	"time"

	"github.com/go-pdf/fpdf"
)

// EstagiarioInfo é o subconjunto de dados de um estagiário que aparece na
// folha — igual FuncionarioInfo, deliberadamente sem CPF/RA (dado
// sensível, nunca no PDF gerado). Sem Matrícula/Função: estagiário não
// tem matrícula, e "função" não se aplica ao cargo de estágio.
type EstagiarioInfo struct {
	Nome              string
	Cargo             string
	SecretariaLotacao string
	Horario           string // campo livre do V3 (ex.: "08:00 às 14:00"), além de Entrada/Saída em separado
	HorarioEntrada    string
	HorarioSaida      string
}

// colunasTabelaEstagiario: Dia + Horário + (Entrada, Assinatura, Saída,
// Assinatura) x2 (Matutino, Vespertino) — uma coluna a mais que
// colunasTabela (funcionário, em pdf.go): o modelo oficial de estagiário
// (FREQUÊNCIA ESTAGIÁRIOS - MODELO.docx) tem uma coluna "HORÁRIO" por
// dia, ausente na folha de servidor — provavelmente porque o horário de
// estagiário pode variar dia a dia (servidor tem turno fixo). Soma =
// 180mm, mesma largura de conteúdo da folha de funcionário.
var colunasTabelaEstagiario = [10]float64{12, 16, 14, 24, 14, 24, 14, 24, 14, 24}

// GerarFolhaFrequenciaEstagiario monta o PDF individual de um estagiário
// para um período "21 a 20" (ver PeriodoEstagiario) — mesmo timbrado e
// linguagem visual da folha de funcionário (GerarFolhaFrequencia), layout
// adaptado ao modelo oficial de estagiário: sem Matrícula/Função (não se
// aplicam), uma coluna "Horário" a mais na tabela, e "Intervalo: 15
// minutos" fixo (o modelo de funcionário usa "01 hora" — são documentos
// oficiais diferentes, confirmado nos dois .docx de origem).
//
// NOTA DE FIDELIDADE (diferente de GerarFolhaFrequencia): o layout de
// funcionário foi conferido pixel a pixel contra um PDF REAL gerado pelo
// V3 antigo (ver BACKLOG.md item 6). Não existe um PDF de estagiário real
// pra fazer o mesmo — o V3 nunca chegou a gerar um exemplo que sobrevivesse
// pra comparação. Este layout foi reconstruído a partir de duas fontes
// primárias mesmo assim (não é suposição): o texto/estrutura de tabela do
// .docx original (FREQUÊNCIA ESTAGIÁRIOS - MODELO.docx) e a lógica de
// geração real (routes/converte_estagiario.py no backend legado) — os
// CAMPOS, o texto e a ORDEM DE PRIORIDADE de sábado/domingo/ponto
// facultativo/recesso/feriado são fiéis a essas fontes. O que não foi
// verificado contra um documento real é a disposição exata em mm; a usada
// aqui é uma adaptação no mesmo estilo já validado da folha de
// funcionário. Renderizado e conferido visualmente (não só o texto —
// mesma desconfiança de pdftotext/terminal documentada pro funcionário):
// timbrado, tabela e destaque de RECESSO saem corretos, cabe numa página
// só mesmo em período de 31 dias.
func GerarFolhaFrequenciaEstagiario(info EstagiarioInfo, periodoLabel string, ano int, dias []Dia) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margemEsq, topoConteudo, margemDir)
	pdf.SetAutoPageBreak(false, 0)
	tr := pdf.UnicodeTranslatorFromDescriptor("cp1252")

	imgName := "timbrado"
	pdf.RegisterImageOptionsReader(imgName, fpdf.ImageOptions{ImageType: "JPG"}, bytes.NewReader(timbradoJPG))
	pdf.SetHeaderFunc(func() {
		pdf.ImageOptions(imgName, 0, 0, 210, 297, false, fpdf.ImageOptions{ImageType: "JPG"}, 0, "")
	})

	pdf.AddPage()
	desenharCabecalhoInfoEstagiario(pdf, tr, info, periodoLabel, ano, dias)
	y := desenharCabecalhoTabelaEstagiario(pdf, tr, pdf.GetY())

	const rowH = 5.2
	for _, dia := range dias {
		if y+rowH > baseConteudo {
			pdf.AddPage()
			y = desenharCabecalhoTabelaEstagiario(pdf, tr, topoConteudo)
		}
		desenharLinhaDiaEstagiario(pdf, tr, dia, y, rowH)
		y += rowH
	}

	pdf.SetY(y + 4)
	pdf.SetX(margemEsq)
	pdf.SetFont("Helvetica", "", 7)
	pdf.CellFormat(0, 4, tr(fmt.Sprintf("Documento gerado em %s pelo sistema SEJUSC RH.", time.Now().Format("02/01/2006 15:04"))), "", 1, "L", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("frequencia: gerar PDF de estagiário: %w", err)
	}
	return buf.Bytes(), nil
}

func desenharCabecalhoInfoEstagiario(pdf *fpdf.Fpdf, tr func(string) string, info EstagiarioInfo, periodoLabel string, ano int, dias []Dia) {
	pdf.SetY(topoConteudo)
	pdf.SetX(margemEsq)

	pdf.SetFillColor(76, 175, 80)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(180, 6, tr("FREQUÊNCIA MENSAL"), "1", 1, "C", true, 0, "") // mesmo título do modelo de funcionário — confirmado no .docx de origem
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

	linha([2]string{"Período:", periodoLabel}, [2]string{"Ano:", fmt.Sprintf("%d", ano)})
	linha([2]string{"Departamento/Setor:", info.SecretariaLotacao})
	linha(
		[2]string{"Horário:", horarioResumoEstagiario(info)},
		[2]string{"Entrada:", info.HorarioEntrada},
	)
	linha(
		[2]string{"Intervalo:", "15 minutos"}, // fixo — mesmo valor do modelo oficial de estagiário (o de funcionário usa "01 hora"), não é campo por pessoa
		[2]string{"Saída:", info.HorarioSaida},
	)

	// Nome | Cargo — sem Matrícula/Função (estagiário não tem matrícula,
	// e função não se aplica), ao contrário do cabeçalho de funcionário.
	larguras := [2]float64{90, 90}
	rotulos := [2]string{"Nome", "Cargo"}
	valores := [2]string{info.Nome, orTraco(info.Cargo)}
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
	pdf.CellFormat(180, 4, tr(fmt.Sprintf("Dias úteis no período: %d", ContarDiasUteis(dias))), "", 1, "L", false, 0, "")
}

func horarioResumoEstagiario(info EstagiarioInfo) string {
	if info.Horario != "" {
		return info.Horario
	}
	if info.HorarioEntrada != "" && info.HorarioSaida != "" {
		return info.HorarioEntrada + " às " + info.HorarioSaida
	}
	return "-"
}

// desenharCabecalhoTabelaEstagiario espelha desenharCabecalhoTabela
// (funcionário, em pdf.go), com a coluna "Horário" a mais entre Dia e
// Matutino/Vespertino.
func desenharCabecalhoTabelaEstagiario(pdf *fpdf.Fpdf, tr func(string) string, y float64) float64 {
	const alturaCabecalho = 4.5
	pdf.SetY(y)
	pdf.SetX(margemEsq)
	pdf.SetFillColor(230, 230, 230)
	pdf.SetFont("Helvetica", "B", 8)

	c := colunasTabelaEstagiario
	pdf.CellFormat(c[0], alturaCabecalho, "", "1", 0, "C", true, 0, "")
	pdf.CellFormat(c[1], alturaCabecalho, "", "1", 0, "C", true, 0, "")
	pdf.CellFormat(c[2]+c[3]+c[4]+c[5], alturaCabecalho, tr("MATUTINO"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(c[6]+c[7]+c[8]+c[9], alturaCabecalho, tr("VESPERTINO"), "1", 1, "C", true, 0, "")

	pdf.SetX(margemEsq)
	rotulos := [10]string{"Dia", "Horário", "Entrada", "Assinatura", "Saída", "Assinatura", "Entrada", "Assinatura", "Saída", "Assinatura"}
	pdf.SetFont("Helvetica", "B", 7)
	for i, r := range rotulos {
		pdf.CellFormat(c[i], alturaCabecalho, tr(r), "1", 0, "C", true, 0, "")
	}
	pdf.Ln(alturaCabecalho)
	return pdf.GetY()
}

func desenharLinhaDiaEstagiario(pdf *fpdf.Fpdf, tr func(string) string, dia Dia, y, rowH float64) {
	pdf.SetXY(margemEsq, y)
	especial := dia.Situacao != SituacaoUtil
	if especial {
		pdf.SetFillColor(corFundoR, corFundoG, corFundoB)
	}

	c := colunasTabelaEstagiario
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(c[0], rowH, fmt.Sprintf("%02d", dia.Data.Day()), "1", 0, "C", especial, 0, "")

	if especial {
		largura := c[1] + c[2] + c[3] + c[4] + c[5] + c[6] + c[7] + c[8] + c[9]
		pdf.SetFont("Helvetica", "B", 7)
		pdf.CellFormat(largura, rowH, tr(situacaoLabel(dia.Situacao)), "1", 1, "C", true, 0, "")
		return
	}

	for i := 1; i < 10; i++ {
		pdf.CellFormat(c[i], rowH, "", "1", 0, "C", false, 0, "")
	}
	pdf.Ln(rowH)
}
