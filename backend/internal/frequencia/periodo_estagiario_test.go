package frequencia

import (
	"testing"
	"time"
)

func TestPeriodoEstagiario(t *testing.T) {
	tests := []struct {
		nome       string
		ano, mes   int
		wantInicio time.Time
		wantFim    time.Time
	}{
		{
			"mês comum (agosto → 21/08 a 20/09)",
			2026, 8,
			time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC),
			time.Date(2026, 9, 20, 0, 0, 0, 0, time.UTC),
		},
		{
			// Caso real que motivou esta função: o período vira o ano
			// (21/dez a 20/jan do ano seguinte) — ver
			// converte_estagiario.py no backend legado.
			"dezembro cruza o ano (21/12 a 20/01)",
			2026, 12,
			time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
			time.Date(2027, 1, 20, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			inicio, fim := PeriodoEstagiario(tt.ano, tt.mes)
			if !inicio.Equal(tt.wantInicio) {
				t.Errorf("inicio = %v, want %v", inicio, tt.wantInicio)
			}
			if !fim.Equal(tt.wantFim) {
				t.Errorf("fim = %v, want %v", fim, tt.wantFim)
			}
		})
	}
}

func TestMontarDiasDoPeriodo_QuantidadeDeDias(t *testing.T) {
	// 21/08 a 20/09/2026: 11 dias de agosto (21..31) + 20 de setembro = 31.
	inicio, fim := PeriodoEstagiario(2026, 8)
	dias := MontarDiasDoPeriodo(inicio, fim, nil, nil, nil, nil)
	if len(dias) != 31 {
		t.Errorf("len(dias) = %d, want 31", len(dias))
	}
	if !dias[0].Data.Equal(inicio) {
		t.Errorf("primeiro dia = %v, want %v", dias[0].Data, inicio)
	}
	if !dias[len(dias)-1].Data.Equal(fim) {
		t.Errorf("último dia = %v, want %v", dias[len(dias)-1].Data, fim)
	}
}

func TestMontarDiasDoPeriodo_Recesso(t *testing.T) {
	inicio, fim := PeriodoEstagiario(2026, 8)
	recessoInicio := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC) // segunda-feira
	recessoFinal := time.Date(2026, 8, 25, 0, 0, 0, 0, time.UTC)  // terça-feira

	dias := MontarDiasDoPeriodo(inicio, fim, nil, nil, &recessoInicio, &recessoFinal)

	for _, d := range dias {
		dentro := !d.Data.Before(recessoInicio) && !d.Data.After(recessoFinal)
		if dentro && d.Situacao != SituacaoRecesso {
			t.Errorf("%v (dentro do recesso) classificado como %v, want %v", d.Data, d.Situacao, SituacaoRecesso)
		}
		if !dentro && d.Situacao == SituacaoRecesso {
			t.Errorf("%v (fora do recesso) classificado como %v", d.Data, d.Situacao)
		}
	}
}

func TestMontarDiasDoPeriodo_PrioridadeFimDeSemanaSobreRecesso(t *testing.T) {
	// 22/08/2026 é um sábado — mesmo dentro do intervalo de recesso,
	// fim de semana sempre vence (mesma ordem de prioridade do V3:
	// cria_dias_da_celula, sábado/domingo checados primeiro).
	inicio, fim := PeriodoEstagiario(2026, 8)
	recessoInicio := time.Date(2026, 8, 21, 0, 0, 0, 0, time.UTC)
	recessoFinal := time.Date(2026, 8, 28, 0, 0, 0, 0, time.UTC)
	sabado := time.Date(2026, 8, 22, 0, 0, 0, 0, time.UTC)

	dias := MontarDiasDoPeriodo(inicio, fim, nil, nil, &recessoInicio, &recessoFinal)
	for _, d := range dias {
		if d.Data.Equal(sabado) {
			if d.Situacao != SituacaoSabado {
				t.Errorf("sábado dentro do recesso classificado como %v, want %v", d.Situacao, SituacaoSabado)
			}
			return
		}
	}
	t.Fatal("data de teste não apareceu na lista de dias")
}

func TestMontarDiasDoPeriodo_RecessoTemPrioridadeSobreFeriado(t *testing.T) {
	// Mesma data como feriado E dentro do recesso — recesso vence (ordem
	// do V3: ponto facultativo > recesso > feriado).
	inicio, fim := PeriodoEstagiario(2026, 8)
	umaQuarta := time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC)
	recessoInicio, recessoFinal := umaQuarta, umaQuarta

	dias := MontarDiasDoPeriodo(inicio, fim, []time.Time{umaQuarta}, nil, &recessoInicio, &recessoFinal)
	for _, d := range dias {
		if d.Data.Equal(umaQuarta) {
			if d.Situacao != SituacaoRecesso {
				t.Errorf("dia que é feriado E recesso ficou %v, want %v (prioridade)", d.Situacao, SituacaoRecesso)
			}
			return
		}
	}
	t.Fatal("data de teste não apareceu na lista de dias")
}

func TestMontarDiasDoPeriodo_PontoFacultativoTemPrioridadeSobreRecesso(t *testing.T) {
	inicio, fim := PeriodoEstagiario(2026, 8)
	umaQuarta := time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC)
	recessoInicio, recessoFinal := umaQuarta, umaQuarta

	dias := MontarDiasDoPeriodo(inicio, fim, nil, []time.Time{umaQuarta}, &recessoInicio, &recessoFinal)
	for _, d := range dias {
		if d.Data.Equal(umaQuarta) {
			if d.Situacao != SituacaoPontoFacultativo {
				t.Errorf("dia que é ponto facultativo E recesso ficou %v, want %v (prioridade)", d.Situacao, SituacaoPontoFacultativo)
			}
			return
		}
	}
	t.Fatal("data de teste não apareceu na lista de dias")
}

func TestMontarDiasDoPeriodo_SemRecesso(t *testing.T) {
	// nil/nil (estagiário sem recesso cadastrado) não deve gerar pânico
	// nem marcar nada como recesso.
	inicio, fim := PeriodoEstagiario(2026, 8)
	dias := MontarDiasDoPeriodo(inicio, fim, nil, nil, nil, nil)
	for _, d := range dias {
		if d.Situacao == SituacaoRecesso {
			t.Errorf("%v marcado como recesso sem nenhum recesso informado", d.Data)
		}
	}
}
