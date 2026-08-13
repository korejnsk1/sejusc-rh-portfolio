package models

// DashboardMetricas agrega os indicadores exibidos na tela inicial
// (Dashboard.jsx). Calculado sob demanda a cada chamada a
// GET /api/dashboard/metricas — os volumes deste sistema (centenas de
// registros) não justificam cache ainda; se o volume crescer muito,
// reavaliar.
//
// Nenhum campo aqui expõe dado sensível (CPF, RG, dados bancários etc.):
// nome, cargo e datas de nascimento/contrato não são criptografados no
// schema (ver migrations/000001_init_schema.up.sql), então este endpoint
// não precisa tocar internal/crypto — só agregações SQL diretas.
//
// Métricas do backlog (item 9) que NÃO estão aqui, e por quê:
//   - "Documentos pendentes": a tabela `documentos` existe no schema mas
//     upload/download ainda não foram implementados (item 5 do
//     BACKLOG.md) — retornar 0 seria enganoso (pareceria "zero
//     pendências" quando na verdade não há como ter documento nenhum
//     ainda). Adicionar quando o item 5 for feito.
//   - "Férias próximas" (só "em andamento" está aqui): o schema atual
//     guarda período de férias como texto livre em
//     funcionario_ferias.periodo_utilizacao, sem datas computáveis — dá
//     pra saber quem está de férias agora (funcionarios.status='ferias'),
//     não quem entra em férias em breve. Mesma limitação documentada na
//     seção de Frequência do BACKLOG.md.
type DashboardMetricas struct {
	FuncionariosAtivos   int64 `json:"funcionarios_ativos"`
	EstagiariosAtivos    int64 `json:"estagiarios_ativos"`
	FuncionariosEmFerias int64 `json:"funcionarios_em_ferias"`

	// AniversariantesDoMes lista quem faz aniversário no mês corrente
	// (servidor local), ordenado por dia. Só funcionários — estagiarios
	// nunca teve coluna de data de nascimento, nem no V3.
	AniversariantesDoMes []AniversarianteResumo `json:"aniversariantes_do_mes"`

	// EstagiosVencendoEm30Dias lista estágios ativos cujo data_fim_estagio
	// cai dentro dos próximos 30 dias — janela fixa por ora; se precisar
	// virar configurável, dá pra expor via query param futuramente.
	EstagiosVencendoEm30Dias []EstagioVencendoResumo `json:"estagios_vencendo_em_30_dias"`
}

type AniversarianteResumo struct {
	ID    int64   `json:"id" db:"id"`
	Nome  string  `json:"nome" db:"nome"`
	Cargo *string `json:"cargo,omitempty" db:"cargo"`
	Dia   int     `json:"dia" db:"dia"`
}

type EstagioVencendoResumo struct {
	ID             int64   `json:"id" db:"id"`
	Nome           string  `json:"nome" db:"nome"`
	Cargo          *string `json:"cargo,omitempty" db:"cargo"`
	DataFimEstagio *Date   `json:"data_fim_estagio,omitempty" db:"data_fim_estagio"`
}
