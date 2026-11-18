// Package frequencia gera as folhas de frequência (PDF individual) e os
// lotes por setor (ZIP) — a funcionalidade central do sistema antigo
// (era literalmente chamado "sistema_frequenciarh").
package frequencia

import "time"

// Situacao classifica um dia do mês pra folha de frequência. A ordem de
// prioridade quando mais de uma se aplicaria ao mesmo dia (replicando o
// V3): fim de semana sempre vence; ponto facultativo vence feriado.
type Situacao string

const (
	SituacaoUtil             Situacao = "util"
	SituacaoSabado           Situacao = "sabado"
	SituacaoDomingo          Situacao = "domingo"
	SituacaoFeriado          Situacao = "feriado"
	SituacaoPontoFacultativo Situacao = "ponto_facultativo"
	// SituacaoRecesso só é usada na frequência de ESTAGIÁRIO (ver
	// MontarDiasDoPeriodo/PeriodoEstagiario).
	SituacaoRecesso Situacao = "recesso"
	// SituacaoFerias marca período de férias, tanto de funcionário
	// (MontarDiasDoMesComFerias, models.FuncionarioFerias.DataInicio/
	// DataFim) quanto de estagiário (MontarDiasDoPeriodoComFerias,
	// models.EstagiarioFerias) — independente de SituacaoRecesso, que é só
	// o recesso acadêmico do estagiário.
	SituacaoFerias Situacao = "ferias"
	// SituacaoLicencaMaternidade, SituacaoLicencaPaternidade e
	// SituacaoLicencaMedica são os outros "tipos" possíveis de um registro
	// de FuncionarioFerias/EstagiarioFerias (ver campo Tipo) — mesmo
	// mecanismo de Intervalo/período especial que férias, só muda o
	// rótulo. Ver comentário de Intervalo.
	SituacaoLicencaMaternidade Situacao = "licenca_maternidade"
	SituacaoLicencaPaternidade Situacao = "licenca_paternidade"
	SituacaoLicencaMedica      Situacao = "licenca_medica"
	SituacaoLicencaEspecial    Situacao = "licenca_especial"
)

// Dia é uma linha da grade de dias do mês.
type Dia struct {
	Data     time.Time
	Situacao Situacao
}

// MontarDiasDoMes gera a lista de dias de um mês (1..N), classificando
// cada um como útil, sábado, domingo, feriado ou ponto facultativo.
// `feriados` e `pontosFacultativos` devem conter só as datas do ano em
// questão — comparação é por ano/mês/dia, ignorando hora. Feriado e
// ponto facultativo em fim de semana não têm efeito (fim de semana já
// não é dia útil de qualquer forma).
func MontarDiasDoMes(ano, mes int, feriados, pontosFacultativos []time.Time) []Dia {
	return MontarDiasDoMesComFerias(ano, mes, feriados, pontosFacultativos, nil)
}

// Intervalo é um par de datas [Inicio, Fim] inclusive marcado com uma
// Situacao (hoje SituacaoFerias ou SituacaoLicencaMaternidade — ver campo
// Tipo de models.FuncionarioFerias/EstagiarioFerias) — usado tanto no mês
// calendário de funcionário (MontarDiasDoMesComFerias) quanto no período
// "21 a 20" de estagiário (MontarDiasDoPeriodoComFerias). Um
// funcionário/estagiário pode ter vários registros na tabela; o chamador
// passa só os que se sobrepõem ao período em questão.
type Intervalo struct {
	Inicio, Fim time.Time
	Situacao    Situacao
}

// MontarDiasDoMesComFerias espelha MontarDiasDoMes, mas também marca
// qualquer dia dentro de algum dos `especiais` com a Situacao daquele
// intervalo (férias ou licença maternidade) — mesmo mecanismo de
// MontarDiasDoPeriodo/recesso (estagiário), aplicado ao mês calendário de
// funcionário. `especiais` vazio/nil se comporta exatamente como
// MontarDiasDoMes.
func MontarDiasDoMesComFerias(ano, mes int, feriados, pontosFacultativos []time.Time, especiais []Intervalo) []Dia {
	primeiroDia := time.Date(ano, time.Month(mes), 1, 0, 0, 0, 0, time.UTC)
	ultimoDia := primeiroDia.AddDate(0, 1, -1)
	return MontarDiasDoIntervaloComFerias(primeiroDia, ultimoDia, feriados, pontosFacultativos, especiais)
}

// MontarDiasDoIntervaloComFerias espelha MontarDiasDoMesComFerias (mesma
// classificação de funcionário, sem recesso), mas pra um intervalo
// arbitrário [inicio, fim] inclusive — usado quando a folha é gerada só
// pra um recorte de dias do mês (ver Recorte).
func MontarDiasDoIntervaloComFerias(inicio, fim time.Time, feriados, pontosFacultativos []time.Time, especiais []Intervalo) []Dia {
	feriadoSet := dataSet(feriados)
	pontoFacSet := dataSet(pontosFacultativos)

	dias := make([]Dia, 0, 31)
	for d := inicio; !d.After(fim); d = d.AddDate(0, 0, 1) {
		dias = append(dias, Dia{Data: d, Situacao: classificar(d, feriadoSet, pontoFacSet, especiais)})
	}
	return dias
}

// classificar aplica a mesma ordem de prioridade documentada em
// classificarPeriodo (fim de semana > ponto facultativo > período especial
// > feriado), com férias/licença maternidade de funcionário no lugar de
// recesso de estagiário.
func classificar(d time.Time, feriados, pontosFacultativos map[string]bool, especiais []Intervalo) Situacao {
	switch d.Weekday() {
	case time.Saturday:
		return SituacaoSabado
	case time.Sunday:
		return SituacaoDomingo
	}
	chave := d.Format("2006-01-02")
	if pontosFacultativos[chave] {
		return SituacaoPontoFacultativo
	}
	if s, ok := encontrarIntervalo(d, especiais); ok {
		return s
	}
	if feriados[chave] {
		return SituacaoFeriado
	}
	return SituacaoUtil
}

// encontrarIntervalo devolve a Situacao do primeiro intervalo que cobre o
// dia `d` (nenhum intervalo real se sobrepõe a outro pro mesmo
// funcionário/estagiário, então a ordem entre eles não importa na
// prática).
func encontrarIntervalo(d time.Time, intervalos []Intervalo) (Situacao, bool) {
	dd := d.Format("2006-01-02")
	for _, iv := range intervalos {
		if dd >= iv.Inicio.Format("2006-01-02") && dd <= iv.Fim.Format("2006-01-02") {
			return iv.Situacao, true
		}
	}
	return "", false
}

func dataSet(datas []time.Time) map[string]bool {
	set := make(map[string]bool, len(datas))
	for _, d := range datas {
		set[d.Format("2006-01-02")] = true
	}
	return set
}

// ContarDiasUteis retorna quantos dias da lista são úteis (não
// sábado/domingo/feriado/ponto facultativo/recesso) — usado no resumo no
// topo da folha.
func ContarDiasUteis(dias []Dia) int {
	n := 0
	for _, d := range dias {
		if d.Situacao == SituacaoUtil {
			n++
		}
	}
	return n
}

// PeriodoEstagiario calcula o intervalo [21 do mês `mes`/`ano`, 20 do mês
// seguinte] usado na frequência de ESTAGIÁRIO — confirmado contra a fonte
// real do V3 (routes/converte_estagiario.py, calcula_periodo_21_a_20):
// só estagiário usa esse período, servidor usa mês calendário normal (já
// confirmado antes neste projeto, ver BACKLOG.md item 6). `mes`/`ano` são
// o mês/ano de INÍCIO do período (o dia 21); quando `mes` é dezembro, o
// fim (20) cai em janeiro do ano seguinte.
func PeriodoEstagiario(ano, mes int) (inicio, fim time.Time) {
	inicio = time.Date(ano, time.Month(mes), 21, 0, 0, 0, 0, time.UTC)
	mesFim, anoFim := mes+1, ano
	if mesFim > 12 {
		mesFim = 1
		anoFim++
	}
	fim = time.Date(anoFim, time.Month(mesFim), 20, 0, 0, 0, 0, time.UTC)
	return inicio, fim
}

// MontarDiasDoPeriodo gera a grade de dias de um intervalo [inicio, fim]
// (inclusive) — a versão de MontarDiasDoMes usada pela frequência de
// estagiário, que cobre um período "21 a 20" atravessando dois meses (ver
// PeriodoEstagiario) em vez do mês calendário inteiro.
// recessoInicio/recessoFinal (opcionais, nil se o estagiário não tem
// recesso cadastrado) marcam um intervalo de recesso acadêmico.
//
// Prioridade quando mais de uma situação se aplicaria ao mesmo dia,
// replicando a ordem do V3 (cria_dias_da_celula): fim de semana > ponto
// facultativo > recesso > feriado.
func MontarDiasDoPeriodo(inicio, fim time.Time, feriados, pontosFacultativos []time.Time, recessoInicio, recessoFinal *time.Time) []Dia {
	return MontarDiasDoPeriodoComFerias(inicio, fim, feriados, pontosFacultativos, recessoInicio, recessoFinal, nil)
}

// MontarDiasDoPeriodoComFerias espelha MontarDiasDoPeriodo, mas também
// marca qualquer dia dentro de algum dos `especiais` com a Situacao daquele
// intervalo (férias ou licença maternidade) — estagiário também pode ter
// esses períodos registrados (ver models.EstagiarioFerias), independente
// do recesso acadêmico. `especiais` vazio/nil se comporta exatamente como
// MontarDiasDoPeriodo.
//
// Prioridade: fim de semana > ponto facultativo > período especial >
// recesso > feriado (férias/licença, por serem um registro
// pontual/individual, vencem o recesso, que é um bloco só do calendário
// acadêmico).
func MontarDiasDoPeriodoComFerias(inicio, fim time.Time, feriados, pontosFacultativos []time.Time, recessoInicio, recessoFinal *time.Time, especiais []Intervalo) []Dia {
	feriadoSet := dataSet(feriados)
	pontoFacSet := dataSet(pontosFacultativos)

	dias := make([]Dia, 0, 31)
	for d := inicio; !d.After(fim); d = d.AddDate(0, 0, 1) {
		dias = append(dias, Dia{Data: d, Situacao: classificarPeriodo(d, feriadoSet, pontoFacSet, recessoInicio, recessoFinal, especiais)})
	}
	return dias
}

func classificarPeriodo(d time.Time, feriados, pontosFacultativos map[string]bool, recessoInicio, recessoFinal *time.Time, especiais []Intervalo) Situacao {
	switch d.Weekday() {
	case time.Saturday:
		return SituacaoSabado
	case time.Sunday:
		return SituacaoDomingo
	}
	chave := d.Format("2006-01-02")
	if pontosFacultativos[chave] {
		return SituacaoPontoFacultativo
	}
	if s, ok := encontrarIntervalo(d, especiais); ok {
		return s
	}
	if emRecesso(d, recessoInicio, recessoFinal) {
		return SituacaoRecesso
	}
	if feriados[chave] {
		return SituacaoFeriado
	}
	return SituacaoUtil
}

func emRecesso(d time.Time, inicio, fim *time.Time) bool {
	if inicio == nil || fim == nil {
		return false
	}
	dd := d.Format("2006-01-02")
	return dd >= inicio.Format("2006-01-02") && dd <= fim.Format("2006-01-02")
}
