package frequencia

import (
	"bytes"
	"fmt"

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

// GerarFolhaFrequenciaEstagiario monta o PDF individual de um estagiário
// para um período "21 a 20" (ver PeriodoEstagiario). Usa exatamente o
// mesmo layout da folha de servidor (GerarFolhaFrequencia) — timbrado,
// faixa-título verde-limão, tabela DIA × (Entrada, Assinatura, Saída,
// Assinatura) × turno sob o cabeçalho "HORÁRIO", e caixa "ASSINATURA/
// CARIMBO DA CHEFIA IMEDIATA" no rodapé — com o cabeçalho de informações
// adaptado ao modelo oficial de estagiário: "PERÍODO" no lugar de "MÊS",
// "INTERVALO: 15 minutos" (o de servidor usa "01 hora"), só NOME e CARGO
// (sem Matrícula/Função), e o CARGO fixo como "ESTAGIÁRIO(A)" — tudo
// conforme o .docx "FREQUÊNCIA ESTAGIÁRIOS - TIMBRADO_PERÍODO ELEITORAL".
//
// O modelo atual de estagiário NÃO tem mais a coluna "Horário" por dia
// que a versão anterior deste código adicionava; a grade é idêntica à de
// servidor. O modelo oficial é um formulário em branco de 30 linhas —
// aqui o sistema segue preenchendo os dias reais do período e marcando
// sábado/domingo/feriado/ponto facultativo/recesso.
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
	desenharCabecalhoInfoEstagiario(pdf, tr, info, periodoLabel, ano)
	y := desenharCabecalhoTabela(pdf, tr, pdf.GetY())

	const rowH = 5.0
	for _, dia := range dias {
		if y+rowH > baseConteudo {
			pdf.AddPage()
			y = desenharCabecalhoTabela(pdf, tr, topoConteudo)
		}
		desenharLinhaDia(pdf, tr, dia, y, rowH)
		y += rowH
	}

	desenharAssinaturaChefia(pdf, tr, y+3)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("frequencia: gerar PDF de estagiário: %w", err)
	}
	return buf.Bytes(), nil
}

func desenharCabecalhoInfoEstagiario(pdf *fpdf.Fpdf, tr func(string) string, info EstagiarioInfo, periodoLabel string, ano int) {
	pdf.SetY(topoConteudo)
	pdf.SetX(margemEsq)
	pdf.SetTextColor(0, 0, 0)

	const h = 5.0

	// Linha do título: faixa "FREQUÊNCIA MENSAL" à esquerda; PERÍODO/ANO
	// à direita, na mesma linha.
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetFillColor(corTituloR, corTituloG, corTituloB)
	pdf.CellFormat(110, h, tr("FREQUÊNCIA MENSAL"), "1", 0, "C", true, 0, "")
	pdf.SetFillColor(255, 255, 255)
	pdf.CellFormat(18, h, tr("PERÍODO:"), "1", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(22, h, tr(periodoLabel), "1", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(13, h, tr("ANO:"), "1", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(32, h, fmt.Sprintf("%d", ano), "1", 1, "L", false, 0, "")

	// Bloco DEPARTAMENTO/SETOR (célula alta) + à direita HORÁRIO/ENTRADA
	// e INTERVALO/SAÍDA.
	yBloco := pdf.GetY()
	pdf.SetXY(margemEsq, yBloco)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(40, h*2, tr("DEPARTAMENTO/SETOR:"), "1", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(70, h*2, tr(info.SecretariaLotacao), "1", 0, "L", false, 0, "")

	dirCampo := func(lbl, val string, wl, wv float64, ln int) {
		pdf.SetFont("Helvetica", "B", 8)
		pdf.CellFormat(wl, h, tr(lbl), "1", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 8)
		pdf.CellFormat(wv, h, tr(val), "1", ln, "L", false, 0, "")
	}
	pdf.SetXY(margemEsq+110, yBloco)
	dirCampo("HORÁRIO:", horarioResumoEstagiario(info), 20, 22, 0)
	dirCampo("ENTRADA:", info.HorarioEntrada, 20, 23, 1)
	pdf.SetXY(margemEsq+110, yBloco+h)
	dirCampo("INTERVALO:", "15 MINUTOS", 20, 22, 0) // fixo — mesmo valor do modelo oficial de estagiário
	dirCampo("SAÍDA:", info.HorarioSaida, 20, 23, 1)

	// Nome | Cargo — sem Matrícula/Função. O CARGO é fixo "ESTAGIÁRIO(A)",
	// como no modelo oficial (que não usa o cargo específico da vaga).
	pdf.SetXY(margemEsq, yBloco+h*2)
	larguras := [2]float64{117, 78}
	rotulos := [2]string{"NOME", "CARGO"}
	valores := [2]string{info.Nome, "ESTAGIÁRIO(A)"}
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetFillColor(corCabecalhoR, corCabecalhoG, corCabecalhoB)
	for i, r := range rotulos {
		pdf.CellFormat(larguras[i], h, tr(r), "1", 0, "C", true, 0, "")
	}
	pdf.Ln(h)
	pdf.SetX(margemEsq)
	pdf.SetFont("Helvetica", "", 8)
	for i, v := range valores {
		pdf.CellFormat(larguras[i], h, tr(v), "1", 0, "C", false, 0, "")
	}
	pdf.Ln(h)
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
