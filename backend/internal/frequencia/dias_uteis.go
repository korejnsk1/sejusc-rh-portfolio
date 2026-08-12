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
	feriadoSet := dataSet(feriados)
	pontoFacSet := dataSet(pontosFacultativos)

	primeiroDia := time.Date(ano, time.Month(mes), 1, 0, 0, 0, 0, time.UTC)
	ultimoDia := primeiroDia.AddDate(0, 1, -1)

	dias := make([]Dia, 0, 31)
	for d := primeiroDia; !d.After(ultimoDia); d = d.AddDate(0, 0, 1) {
		dias = append(dias, Dia{Data: d, Situacao: classificar(d, feriadoSet, pontoFacSet)})
	}
	return dias
}

func classificar(d time.Time, feriados, pontosFacultativos map[string]bool) Situacao {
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
	if feriados[chave] {
		return SituacaoFeriado
	}
	return SituacaoUtil
}

func dataSet(datas []time.Time) map[string]bool {
	set := make(map[string]bool, len(datas))
	for _, d := range datas {
		set[d.Format("2006-01-02")] = true
	}
	return set
}

// ContarDiasUteis retorna quantos dias da lista são úteis (não
// sábado/domingo/feriado/ponto facultativo) — usado no resumo no topo da
// folha.
func ContarDiasUteis(dias []Dia) int {
	n := 0
	for _, d := range dias {
		if d.Situacao == SituacaoUtil {
			n++
		}
	}
	return n
}
