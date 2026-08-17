package validate

import (
	"fmt"
	"time"

	"sejuscrh-v4/backend/internal/models"
)

// anoMinimoData é o corte usado por Data() — não é uma regra de negócio
// fina (tipo idade mínima de contratação), só uma trava contra o erro de
// digitação mais comum num campo de data (ano com um dígito a mais/a
// menos, século errado): abaixo disso, nenhum funcionário/dependente
// realmente ativo poderia ter nascido.
//
// Achado ao decidir esse corte, não suposição: já existe 1 funcionário
// real em produção com `data_nascimento = 1111-01-01` (import do V3,
// claramente um valor nunca preenchido de verdade) — ver BACKLOG.md,
// item 11. Por isso esta validação só entra em vigor no Create; aplicá-la
// também no Update travaria a edição desse registro (e de qualquer outro
// caso legado parecido) até alguém corrigir a data por fora do sistema,
// o que não é o objetivo aqui — é impedir que ENTRE dado novo assim, não
// reescrever o que já existe.
const anoMinimoData = 1900

// Data valida que uma *models.Date não é absurda: nem antes de
// anoMinimoData, nem no futuro. nil ou zero (campo ausente/opcional) é
// sempre válido — quem decide se o campo é obrigatório é o handler, não
// este validador. `campo` entra na mensagem de erro pronta pra resposta
// HTTP (ex.: "data de nascimento"), ou "" se válido.
func Data(d *models.Date, campo string) string {
	if d == nil || d.IsZero() {
		return ""
	}
	if d.Year() < anoMinimoData {
		return fmt.Sprintf("%s inválida: ano anterior a %d", campo, anoMinimoData)
	}
	if d.After(time.Now()) {
		return fmt.Sprintf("%s inválida: não pode ser uma data futura", campo)
	}
	return ""
}

// PeriodoData valida só a ORDEM entre duas datas (fim não pode ser antes
// de início) — nenhuma das duas é obrigatória aqui, e nenhum limite de
// ano é aplicado (ao contrário de Data): datas de início/fim de
// curso/contrato/estágio podem legitimamente estar no futuro (contrato
// que começa mês que vem), então só faz sentido checar a ordem relativa
// entre o par. Se qualquer um dos dois for nil/zero, não há o que
// comparar e a função devolve "" (válido).
func PeriodoData(inicio, fim *models.Date, campoInicio, campoFim string) string {
	if inicio == nil || inicio.IsZero() || fim == nil || fim.IsZero() {
		return ""
	}
	if fim.Before(inicio.Time) {
		return fmt.Sprintf("%s (%s) não pode ser anterior a %s (%s)",
			campoFim, fim.Format("2006-01-02"), campoInicio, inicio.Format("2006-01-02"))
	}
	return ""
}
