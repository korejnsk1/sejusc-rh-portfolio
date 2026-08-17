package handlers

import "net/url"

// paginationParams extrai e normaliza ?limit=/?offset= de uma querystring —
// usado por toda listagem paginada da API (funcionários, estagiários,
// auditoria, lotes de frequência em ZIP, busca global). Antes cada handler
// repetia o mesmo clamp na mão, com o risco real de um deles divergir sem
// querer (ex.: aceitar limit=0 ou negativo, ou esquecer de tratar offset
// negativo).
//
// defaultLimit também é usado como fallback quando limit vem
// zerado/negativo/acima de maxLimit — não é só o valor de quando o
// parâmetro está ausente.
func paginationParams(q url.Values, defaultLimit, maxLimit int) (limit, offset int) {
	limit = parseIntDefault(q.Get("limit"), defaultLimit)
	if limit <= 0 || limit > maxLimit {
		limit = defaultLimit
	}
	offset = parseIntDefault(q.Get("offset"), 0)
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
