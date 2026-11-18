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
// nenhum arquivo externo estar presente no container. É o MESMO timbrado
// usado nos modelos oficiais atuais ("FREQUÊNCIA ... - TIMBRADO_PERÍODO
// ELEITORAL"): logo "GOVERNO DO AMAZONAS" no topo, endereço da SEJUSC no
// rodapé, corpo em branco.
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

// Cores do modelo oficial atual ("FREQUÊNCIA MENSAL - TIMBRADO_PERÍODO
// ELEITORAL", .docx):
//   - corTituloR/G/B  = verde-limão 99FF66 da faixa "FREQUÊNCIA MENSAL"
//   - corCabecalhoR/G/B = verde-claro CBE0C0 das linhas de cabeçalho
//     ("HORÁRIO", "MATUTINO/VESPERTINO", "DIA")
//   - corFundoEspecial (C5E0B4) NÃO existe no modelo (que é um formulário
//     em branco); é mantida do V3 pra marcar sábado/domingo/feriado/ponto
//     facultativo/recesso nas folhas que o sistema gera já preenchidas.
const (
	corTituloR, corTituloG, corTituloB          = 153, 255, 102
	corCabecalhoR, corCabecalhoG, corCabecalhoB = 203, 224, 192
	corFundoR, corFundoG, corFundoB             = 197, 224, 180

	// Margens de 7,5mm em cada lado → 195mm de área útil, igual ao modelo
	// oficial (o V3/versão anterior usava 15mm / 180mm).
	margemEsq, margemDir = 7.5, 7.5
	larguraConteudo      = 210.0 - margemEsq - margemDir

	// topoConteudo/baseConteudo deixam espaço pro timbrado (logo no topo,
	// endereço/rodapé embaixo). Medido por análise de pixel do JPG
	// (1448x2048): a área livre real vai de ~26.5mm a ~266.8mm — estas
	// constantes ficam com ~3-5mm de folga pra dentro dessa faixa, não
	// coladas nela. O documento inteiro (cabeçalho + tabela de até 31
	// dias + caixa de assinatura) precisa caber numa página só — ver o
	// orçamento de altura no comentário de GerarFolhaFrequencia.
	topoConteudo = 30.0
	baseConteudo = 262.0
)

// GerarFolhaFrequencia monta o PDF individual de um funcionário para um
// mês/ano, no layout do documento oficial atual usado pela SEJUSC
// ("FREQUÊNCIA MENSAL - TIMBRADO_PERÍODO ELEITORAL"): timbrado completo,
// faixa-título verde-limão, grade de informações com DEPARTAMENTO/SETOR à
// esquerda e HORÁRIO/INTERVALO/ENTRADA/SAÍDA à direita, tabela
// DIA × (Entrada, Assinatura, Saída, Assinatura) × (Matutino, Vespertino)
// sob um cabeçalho "HORÁRIO", e uma caixa "ASSINATURA/CARIMBO DA CHEFIA
// IMEDIATA" no rodapé. O modelo oficial é um formulário em branco de 30
// linhas; aqui o sistema continua preenchendo os dias reais do mês e
// marcando sábado/domingo/feriado/ponto facultativo — que é a função do
// recurso. Retorna os bytes do PDF prontos pra salvar em disco ou servir
// direto numa resposta HTTP.
//
// Tem que caber numa página só, mesmo em mês de 31 dias — orçamento de
// altura dentro da faixa livre (232mm, de topoConteudo a baseConteudo):
// cabeçalho de informações ~25mm + cabeçalho da tabela ~13mm + 31 linhas
// de dia a 5.0mm = 155mm + caixa de assinatura ~22mm ≈ 215mm, sobrando
// folga. desenharCabecalhoTabela e a caixa de assinatura têm quebra de
// página de segurança, mas o objetivo é nunca precisar dela.
func GerarFolhaFrequencia(info FuncionarioInfo, ano, mes int, dias []Dia) ([]byte, error) {
	return GerarFolhaFrequenciaPeriodo(info, ano, mes, "", dias)
}

// GerarFolhaFrequenciaPeriodo espelha GerarFolhaFrequencia, mas quando
// `periodoLabel` não é vazio (folha de um recorte de dias do mês — ver
// Recorte.Label) o cabeçalho mostra "PERÍODO: DD/MM a DD/MM" no lugar de
// "MÊS: <nome do mês>", igual à folha de estagiário. `dias` deve conter só
// os dias do recorte.
func GerarFolhaFrequenciaPeriodo(info FuncionarioInfo, ano, mes int, periodoLabel string, dias []Dia) ([]byte, error) {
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
	desenharCabecalhoInfo(pdf, tr, info, ano, mes, periodoLabel)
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
		return nil, fmt.Errorf("frequencia: gerar PDF: %w", err)
	}
	return buf.Bytes(), nil
}

// colunasTabela em mm: Dia + (Entrada, Assinatura, Saída, Assinatura) × 2
// (Matutino, Vespertino). Soma = 195mm (larguraConteudo). As colunas de
// Assinatura são as largas (espaço pra assinar), como no modelo oficial.
// Estagiário usa exatamente a mesma grade — o modelo atual de estagiário
// não tem mais a coluna "Horário" por dia que a versão anterior tinha.
var colunasTabela = [9]float64{11, 15.5, 30.5, 15.5, 30.5, 15.5, 30.5, 15.5, 30.5}

func desenharCabecalhoInfo(pdf *fpdf.Fpdf, tr func(string) string, info FuncionarioInfo, ano, mes int, periodoLabel string) {
	pdf.SetY(topoConteudo)
	pdf.SetX(margemEsq)
	pdf.SetTextColor(0, 0, 0)

	const h = 5.0

	// Linha do título: faixa "FREQUÊNCIA MENSAL" (verde-limão, texto
	// preto) ocupando só a esquerda; MÊS/ANO à direita, na mesma linha.
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetFillColor(corTituloR, corTituloG, corTituloB)
	pdf.CellFormat(110, h, tr("FREQUÊNCIA MENSAL"), "1", 0, "C", true, 0, "")
	pdf.SetFillColor(255, 255, 255)
	if periodoLabel != "" {
		// Mesmas larguras do cabeçalho de estagiário (18+22 = 14+26).
		pdf.CellFormat(18, h, tr("PERÍODO:"), "1", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 8)
		pdf.CellFormat(22, h, tr(periodoLabel), "1", 0, "L", false, 0, "")
	} else {
		pdf.CellFormat(14, h, tr("MÊS:"), "1", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 8)
		pdf.CellFormat(26, h, tr(meses[mes]), "1", 0, "L", false, 0, "")
	}
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(13, h, tr("ANO:"), "1", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(32, h, fmt.Sprintf("%d", ano), "1", 1, "L", false, 0, "")

	// Bloco DEPARTAMENTO/SETOR (célula alta, 2 linhas) + à direita duas
	// linhas: HORÁRIO/ENTRADA e INTERVALO/SAÍDA.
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
	dirCampo("HORÁRIO:", horarioResumo(info), 20, 22, 0)
	dirCampo("ENTRADA:", info.HorarioEntrada, 20, 23, 1)
	pdf.SetXY(margemEsq+110, yBloco+h)
	dirCampo("INTERVALO:", "01 HORA", 20, 22, 0) // fixo — mesmo valor do modelo oficial de servidor
	dirCampo("SAÍDA:", info.HorarioSaida, 20, 23, 1)

	// Nome | Matrícula | Cargo | Função — cabeçalho + valores, como no
	// modelo oficial (FUNÇÃO fica em branco lá; aqui preenchemos já que
	// temos o dado).
	pdf.SetXY(margemEsq, yBloco+h*2)
	larguras := [4]float64{78, 39, 39, 39}
	rotulos := [4]string{"NOME", "MATRÍCULA", "CARGO", "FUNÇÃO"}
	valores := [4]string{info.Nome, orTraco(info.Matricula), orTraco(info.Cargo), orTraco(info.Funcao)}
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

func horarioResumo(info FuncionarioInfo) string {
	if info.HorarioEntrada != "" && info.HorarioSaida != "" {
		return info.HorarioEntrada + " às " + info.HorarioSaida
	}
	return "-"
}

// desenharCabecalhoTabela desenha o cabeçalho de colunas do modelo oficial
// a partir de `y`: célula "DIA" alta à esquerda (3 sub-linhas), faixa
// "HORÁRIO" no topo, depois "MATUTINO | VESPERTINO", depois
// "Entrada/Assinatura/Saída/Assinatura" repetido nos dois turnos. Devolve
// o Y seguinte, de onde as linhas de dias começam.
func desenharCabecalhoTabela(pdf *fpdf.Fpdf, tr func(string) string, y float64) float64 {
	const hc = 4.3
	c := colunasTabela
	var larguraGrade float64
	for i := 1; i < 9; i++ {
		larguraGrade += c[i]
	}
	matW := c[1] + c[2] + c[3] + c[4]
	vesW := c[5] + c[6] + c[7] + c[8]

	pdf.SetY(y)
	pdf.SetX(margemEsq)
	pdf.SetFillColor(corCabecalhoR, corCabecalhoG, corCabecalhoB)
	pdf.SetTextColor(0, 0, 0)

	// Linha 1: DIA (alto, 3 sub-linhas) + faixa HORÁRIO.
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(c[0], hc*3, tr("DIA"), "1", 0, "C", true, 0, "")
	pdf.SetFont("Helvetica", "B", 7)
	pdf.CellFormat(larguraGrade, hc, tr("HORÁRIO"), "1", 1, "C", true, 0, "")

	// Linha 2: MATUTINO | VESPERTINO (deslocada após a coluna DIA).
	pdf.SetXY(margemEsq+c[0], y+hc)
	pdf.CellFormat(matW, hc, tr("MATUTINO"), "1", 0, "C", true, 0, "")
	pdf.CellFormat(vesW, hc, tr("VESPERTINO"), "1", 1, "C", true, 0, "")

	// Linha 3: rótulos de coluna.
	pdf.SetXY(margemEsq+c[0], y+hc*2)
	rotulos := [8]string{"ENTRADA", "ASSINATURA", "SAÍDA", "ASSINATURA", "ENTRADA", "ASSINATURA", "SAÍDA", "ASSINATURA"}
	for i, r := range rotulos {
		pdf.CellFormat(c[i+1], hc, tr(r), "1", 0, "C", true, 0, "")
	}
	pdf.Ln(hc)
	return y + hc*3
}

func desenharLinhaDia(pdf *fpdf.Fpdf, tr func(string) string, dia Dia, y, rowH float64) {
	pdf.SetXY(margemEsq, y)
	pdf.SetTextColor(0, 0, 0)
	especial := dia.Situacao != SituacaoUtil
	if especial {
		pdf.SetFillColor(corFundoR, corFundoG, corFundoB)
	}

	c := colunasTabela
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(c[0], rowH, fmt.Sprintf("%02d", dia.Data.Day()), "1", 0, "C", especial, 0, "")

	if especial {
		var largura float64
		for i := 1; i < 9; i++ {
			largura += c[i]
		}
		pdf.SetFont("Helvetica", "B", 7)
		pdf.CellFormat(largura, rowH, tr(situacaoLabel(dia.Situacao)), "1", 1, "C", true, 0, "")
		return
	}

	for i := 1; i < 9; i++ {
		pdf.CellFormat(c[i], rowH, "", "1", 0, "C", false, 0, "")
	}
	pdf.Ln(rowH)
}

// desenharAssinaturaChefia desenha a caixa "ASSINATURA/CARIMBO DA CHEFIA
// IMEDIATA" (com "NOME:" e "CARGO:") do rodapé do modelo oficial, a partir
// de `y`. Se não couber acima de baseConteudo, joga pra uma página nova.
func desenharAssinaturaChefia(pdf *fpdf.Fpdf, tr func(string) string, y float64) {
	const boxW, boxH = 90.0, 22.0
	if y+boxH > baseConteudo {
		pdf.AddPage()
		y = topoConteudo
	}
	x := margemEsq + (larguraConteudo-boxW)/2

	pdf.SetDrawColor(0, 0, 0)
	pdf.SetTextColor(0, 0, 0)
	pdf.Rect(x, y, boxW, boxH, "D")

	pdf.SetXY(x, y+1.5)
	pdf.SetFont("Helvetica", "B", 7)
	pdf.CellFormat(boxW, 3.5, tr("ASSINATURA/ CARIMBO DA CHEFIA IMEDIATA"), "", 1, "C", false, 0, "")

	pdf.SetXY(x+3, y+boxH-8.5)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(boxW-6, 4, tr("NOME:"), "", 2, "L", false, 0, "")
	pdf.SetX(x + 3)
	pdf.CellFormat(boxW-6, 4, tr("CARGO:"), "", 2, "L", false, 0, "")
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
	case SituacaoFerias: // aparece na folha de funcionário E de estagiário
		return "FÉRIAS"
	case SituacaoLicencaMaternidade: // idem, mesma mecânica de férias (ver Intervalo)
		return "LICENÇA MATERNIDADE"
	case SituacaoLicencaPaternidade:
		return "LICENÇA PATERNIDADE"
	case SituacaoLicencaMedica:
		return "LICENÇA MÉDICA"
	case SituacaoLicencaEspecial:
		return "LICENÇA ESPECIAL"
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
