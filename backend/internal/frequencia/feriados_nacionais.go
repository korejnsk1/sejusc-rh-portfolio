package frequencia

import "time"

// FeriadosNacionaisEEstaduais retorna os feriados nacionais (fixos +
// móveis, baseados na Páscoa) e estaduais do Amazonas de um ano — o V3
// usava a lib Python `holidays.Brazil(state='AM')` pra isso; aqui é
// implementado à mão (sem dependência nova) porque é uma lista pequena e
// bem conhecida. Feriados MUNICIPAIS continuam vindo só de
// `feriados_municipais` (CRUD do usuário, ver FeriadoRepository) — nunca
// tentamos adivinhar feriado municipal.
//
// Isso é aproximado, não uma base de feriados completa: cobre o que é
// comum a todo o Brasil mais os estaduais do AM mais conhecidos. Se faltar
// algum feriado estadual específico, cadastre em /api/feriados com
// `estado="AM"` — o cálculo de dias úteis já cruza os dois.
func FeriadosNacionaisEEstaduais(ano int) []time.Time {
	pascoa := calcularPascoa(ano)

	feriados := []time.Time{
		data(ano, 1, 1),                    // Confraternização Universal
		pascoa.AddDate(0, 0, -48),           // Segunda-feira de Carnaval
		pascoa.AddDate(0, 0, -47),           // Terça-feira de Carnaval
		pascoa.AddDate(0, 0, -2),            // Sexta-feira Santa
		pascoa.AddDate(0, 0, 60),            // Corpus Christi
		data(ano, 4, 21),                    // Tiradentes
		data(ano, 5, 1),                     // Dia do Trabalho
		data(ano, 9, 5),                     // Elevação do Amazonas à categoria de província (estadual)
		data(ano, 9, 7),                     // Independência do Brasil
		data(ano, 10, 12),                   // Nossa Senhora Aparecida
		data(ano, 11, 2),                    // Finados
		data(ano, 11, 15),                   // Proclamação da República
		data(ano, 11, 20),                   // Dia Nacional de Zumbi e da Consciência Negra
		data(ano, 12, 25),                   // Natal
	}
	return feriados
}

func data(ano, mes, dia int) time.Time {
	return time.Date(ano, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
}

// calcularPascoa usa o algoritmo de Gauss (via Anonymous/Meeus) pra achar
// a data da Páscoa num ano — base pra Carnaval (Páscoa-48/-47), Sexta
// Santa (Páscoa-2) e Corpus Christi (Páscoa+60).
func calcularPascoa(ano int) time.Time {
	a := ano % 19
	b := ano / 100
	c := ano % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	mes := (h + l - 7*m + 114) / 31
	dia := (h+l-7*m+114)%31 + 1
	return time.Date(ano, time.Month(mes), dia, 0, 0, 0, 0, time.UTC)
}
