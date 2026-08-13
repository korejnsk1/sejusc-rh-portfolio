package frequencia

import (
	"testing"
	"time"
)

// diasDoMesPorDiaSemana varre um mês e devolve a primeira data de cada
// dia da semana pedido — evita depender de "eu sei de cabeça que
// 1/1/2024 foi segunda-feira" (frágil e não autoverificável); usa a
// própria stdlib pra achar datas com o dia da semana que o teste precisa.
func primeiraDataComDiaSemana(ano, mes int, alvo time.Weekday) time.Time {
	d := time.Date(ano, time.Month(mes), 1, 0, 0, 0, 0, time.UTC)
	for d.Weekday() != alvo {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

func TestMontarDiasDoMes_QuantidadeDeDias(t *testing.T) {
	tests := []struct {
		ano, mes int
		want     int
	}{
		{2026, 8, 31}, // agosto — 31 dias
		{2026, 4, 30}, // abril — 30 dias
		{2025, 2, 28}, // fevereiro não bissexto
		{2024, 2, 29}, // fevereiro bissexto
	}
	for _, tt := range tests {
		dias := MontarDiasDoMes(tt.ano, tt.mes, nil, nil)
		if len(dias) != tt.want {
			t.Errorf("MontarDiasDoMes(%d, %d): len = %d, want %d", tt.ano, tt.mes, len(dias), tt.want)
		}
	}
}

func TestMontarDiasDoMes_ClassificacaoFinalDeSemana(t *testing.T) {
	ano, mes := 2026, 8
	dias := MontarDiasDoMes(ano, mes, nil, nil)
	for _, d := range dias {
		switch d.Data.Weekday() {
		case time.Saturday:
			if d.Situacao != SituacaoSabado {
				t.Errorf("%v (sábado) classificado como %v, want %v", d.Data, d.Situacao, SituacaoSabado)
			}
		case time.Sunday:
			if d.Situacao != SituacaoDomingo {
				t.Errorf("%v (domingo) classificado como %v, want %v", d.Data, d.Situacao, SituacaoDomingo)
			}
		default:
			if d.Situacao != SituacaoUtil {
				t.Errorf("%v (dia útil, sem feriado no teste) classificado como %v, want %v", d.Data, d.Situacao, SituacaoUtil)
			}
		}
	}
}

func TestMontarDiasDoMes_Feriado(t *testing.T) {
	ano, mes := 2026, 8
	umaTerca := primeiraDataComDiaSemana(ano, mes, time.Tuesday)

	dias := MontarDiasDoMes(ano, mes, []time.Time{umaTerca}, nil)
	achou := false
	for _, d := range dias {
		if d.Data.Equal(umaTerca) {
			achou = true
			if d.Situacao != SituacaoFeriado {
				t.Errorf("dia marcado como feriado ficou %v, want %v", d.Situacao, SituacaoFeriado)
			}
		}
	}
	if !achou {
		t.Fatal("data de teste não apareceu na lista de dias — problema no setup do teste")
	}
}

func TestMontarDiasDoMes_PontoFacultativoTemPrioridadeSobreFeriado(t *testing.T) {
	// Mesma data nas duas listas — ponto facultativo deve vencer (ver
	// comentário de prioridade em classificar()).
	ano, mes := 2026, 8
	umaQuarta := primeiraDataComDiaSemana(ano, mes, time.Wednesday)

	dias := MontarDiasDoMes(ano, mes, []time.Time{umaQuarta}, []time.Time{umaQuarta})
	for _, d := range dias {
		if d.Data.Equal(umaQuarta) {
			if d.Situacao != SituacaoPontoFacultativo {
				t.Errorf("dia que é feriado E ponto facultativo ficou %v, want %v (prioridade)", d.Situacao, SituacaoPontoFacultativo)
			}
			return
		}
	}
	t.Fatal("data de teste não apareceu na lista de dias")
}

func TestMontarDiasDoMes_FeriadoNoFimDeSemanaNaoMudaClassificacao(t *testing.T) {
	// Feriado que cai num sábado/domingo não tem efeito — já não era dia
	// útil de qualquer forma (ver doc de MontarDiasDoMes).
	ano, mes := 2026, 8
	umSabado := primeiraDataComDiaSemana(ano, mes, time.Saturday)

	dias := MontarDiasDoMes(ano, mes, []time.Time{umSabado}, nil)
	for _, d := range dias {
		if d.Data.Equal(umSabado) {
			if d.Situacao != SituacaoSabado {
				t.Errorf("sábado marcado como feriado ficou %v, want %v (fim de semana sempre vence)", d.Situacao, SituacaoSabado)
			}
			return
		}
	}
	t.Fatal("data de teste não apareceu na lista de dias")
}

func TestContarDiasUteis(t *testing.T) {
	ano, mes := 2026, 8 // agosto/2026: 31 dias
	umaQuinta := primeiraDataComDiaSemana(ano, mes, time.Thursday)
	umaSexta := primeiraDataComDiaSemana(ano, mes, time.Friday)

	dias := MontarDiasDoMes(ano, mes, []time.Time{umaQuinta}, []time.Time{umaSexta})

	totalFimDeSemana := 0
	for _, d := range dias {
		if d.Data.Weekday() == time.Saturday || d.Data.Weekday() == time.Sunday {
			totalFimDeSemana++
		}
	}
	// dias úteis esperados = total - fins de semana - 1 feriado - 1 ponto facultativo
	want := len(dias) - totalFimDeSemana - 2
	if got := ContarDiasUteis(dias); got != want {
		t.Errorf("ContarDiasUteis() = %d, want %d", got, want)
	}
}
