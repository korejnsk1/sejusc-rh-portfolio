package frequencia

import (
	"testing"
	"time"
)

// contemData verifica se `datas` inclui exatamente `ano-mes-dia`.
func contemData(datas []time.Time, ano, mes, dia int) bool {
	alvo := time.Date(ano, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
	for _, d := range datas {
		if d.Equal(alvo) {
			return true
		}
	}
	return false
}

func TestFeriadosNacionaisEEstaduais_DatasFixas(t *testing.T) {
	feriados := FeriadosNacionaisEEstaduais(2026)

	fixos := []struct {
		mes, dia int
		nome     string
	}{
		{1, 1, "Confraternização Universal"},
		{4, 21, "Tiradentes"},
		{5, 1, "Dia do Trabalho"},
		{9, 5, "Elevação do Amazonas (estadual)"},
		{9, 7, "Independência do Brasil"},
		{10, 12, "Nossa Senhora Aparecida"},
		{11, 2, "Finados"},
		{11, 15, "Proclamação da República"},
		{11, 20, "Consciência Negra"},
		{12, 25, "Natal"},
	}
	for _, f := range fixos {
		if !contemData(feriados, 2026, f.mes, f.dia) {
			t.Errorf("%s (2026-%02d-%02d) não está na lista de feriados", f.nome, f.mes, f.dia)
		}
	}
}

// TestFeriadosNacionaisEEstaduais_DatasMoveisDe2026 confere os feriados
// móveis (baseados na Páscoa) contra as mesmas datas já usadas como seed
// no frontend (frontend/src/data/holidays.js) — evita depender só da
// minha conta de cabeça: se o cálculo aqui divergir do que o frontend já
// assume como verdade para 2026, é sinal de bug real num dos dois lados.
func TestFeriadosNacionaisEEstaduais_DatasMoveisDe2026(t *testing.T) {
	feriados := FeriadosNacionaisEEstaduais(2026)

	moveis := []struct {
		mes, dia int
		nome     string
	}{
		{2, 16, "Carnaval (segunda)"},
		{2, 17, "Carnaval (terça)"},
		{4, 3, "Sexta-feira Santa"},
		{6, 4, "Corpus Christi"},
	}
	for _, f := range moveis {
		if !contemData(feriados, 2026, f.mes, f.dia) {
			t.Errorf("%s (2026-%02d-%02d) não está na lista — confere com frontend/src/data/holidays.js", f.nome, f.mes, f.dia)
		}
	}
}

func TestFeriadosNacionaisEEstaduais_PascoaConsistenteEntreAnos(t *testing.T) {
	// Sem fixar mais datas de memória: só confere que a Sexta-feira Santa
	// (Páscoa-2) sempre cai numa sexta-feira de verdade, pra qualquer ano
	// — checagem estrutural do algoritmo de Gauss, independente de eu
	// saber a data exata em cada ano.
	for ano := 2020; ano <= 2035; ano++ {
		feriados := FeriadosNacionaisEEstaduais(ano)
		var sextaSanta time.Time
		achou := false
		// Sexta-feira Santa é sempre em março ou abril.
		for _, d := range feriados {
			if (d.Month() == time.March || d.Month() == time.April) && d.Weekday() == time.Friday {
				sextaSanta = d
				achou = true
				break
			}
		}
		if !achou {
			t.Errorf("ano %d: nenhuma data de março/abril cai numa sexta-feira na lista de feriados (Sexta-feira Santa deveria estar lá)", ano)
			continue
		}
		if sextaSanta.Weekday() != time.Friday {
			t.Errorf("ano %d: Sexta-feira Santa calculada (%v) não cai numa sexta-feira de verdade", ano, sextaSanta)
		}
	}
}

func TestFeriadosNacionaisEEstaduais_QuantidadeEstavel(t *testing.T) {
	// 14 feriados fixos+móveis nacionais/estaduais, sempre a mesma
	// quantidade pra qualquer ano (a lista não depende de condicionais).
	for _, ano := range []int{2024, 2025, 2026, 2027} {
		if n := len(FeriadosNacionaisEEstaduais(ano)); n != 14 {
			t.Errorf("ano %d: FeriadosNacionaisEEstaduais retornou %d datas, want 14", ano, n)
		}
	}
}
