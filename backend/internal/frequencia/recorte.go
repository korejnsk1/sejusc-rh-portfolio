package frequencia

import (
	"fmt"
	"time"
)

// Recorte é um intervalo de dias [DiaInicio, DiaFim] (inclusive) dentro de
// um mês calendário — permite gerar a folha só de uma parte do mês (ex.:
// 05 a 15/11) em vez do mês inteiro (funcionário) ou do período "21 a 20"
// (estagiário). O zero value (Recorte{}) significa "sem recorte": cada tipo
// de folha usa o seu período padrão.
type Recorte struct {
	DiaInicio, DiaFim int
}

// Vazio indica que não há recorte (período padrão da folha).
func (r Recorte) Vazio() bool {
	return r.DiaInicio == 0 && r.DiaFim == 0
}

// UltimoDiaDoMes devolve quantos dias tem o mês `mes`/`ano`.
func UltimoDiaDoMes(ano, mes int) int {
	return time.Date(ano, time.Month(mes)+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// NovoRecorte valida e monta um Recorte pro mês `mes`/`ano`: precisa
// valer 1 <= diaInicio <= diaFim <= último dia do mês.
func NovoRecorte(ano, mes, diaInicio, diaFim int) (Recorte, error) {
	ultimo := UltimoDiaDoMes(ano, mes)
	if diaInicio < 1 || diaInicio > ultimo {
		return Recorte{}, fmt.Errorf("dia inicial inválido: use 1-%d", ultimo)
	}
	if diaFim < 1 || diaFim > ultimo {
		return Recorte{}, fmt.Errorf("dia final inválido: use 1-%d", ultimo)
	}
	if diaInicio > diaFim {
		return Recorte{}, fmt.Errorf("dia inicial não pode ser maior que o dia final")
	}
	return Recorte{DiaInicio: diaInicio, DiaFim: diaFim}, nil
}

// MesInteiro indica que o recorte cobre o mês calendário todo (1 ao
// último dia) — pra folha de funcionário isso é igual a não ter recorte.
func (r Recorte) MesInteiro(ano, mes int) bool {
	return r.DiaInicio == 1 && r.DiaFim == UltimoDiaDoMes(ano, mes)
}

// Datas devolve o intervalo [inicio, fim] do recorte no mês `mes`/`ano`.
func (r Recorte) Datas(ano, mes int) (inicio, fim time.Time) {
	inicio = time.Date(ano, time.Month(mes), r.DiaInicio, 0, 0, 0, 0, time.UTC)
	fim = time.Date(ano, time.Month(mes), r.DiaFim, 0, 0, 0, 0, time.UTC)
	return inicio, fim
}

// Label formata "DD/MM a DD/MM" — mesmo formato do período de estagiário
// (ver periodoLabelEstagiario nos handlers). Vazio se não há recorte.
func (r Recorte) Label(mes int) string {
	if r.Vazio() {
		return ""
	}
	return fmt.Sprintf("%02d/%02d a %02d/%02d", r.DiaInicio, mes, r.DiaFim, mes)
}

// Sufixo vai no nome dos arquivos gerados ("_05-15") pra que a folha de
// um recorte não sobrescreva a do mês inteiro (nem a de outro recorte).
// Vazio se não há recorte.
func (r Recorte) Sufixo() string {
	if r.Vazio() {
		return ""
	}
	return fmt.Sprintf("_%02d-%02d", r.DiaInicio, r.DiaFim)
}
