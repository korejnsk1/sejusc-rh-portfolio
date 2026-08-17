package response

import "net/http"

// Page é o formato padrão de toda listagem paginada da API: os itens da
// página atual mais o total de registros que casam com o filtro (ignorando
// limit/offset) — necessário pro frontend montar paginação de verdade em
// vez de só "existe próxima página?".
type Page[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
}

// Paginated escreve uma resposta paginada padronizada. Substitui os
// structs "listXResponse{Items, Total}" que cada handler de listagem
// (funcionários, estagiários, auditoria, lotes de frequência em ZIP)
// declarava por conta própria, todos com o mesmo formato.
func Paginated[T any](w http.ResponseWriter, status int, items []T, total int64) {
	JSON(w, status, Page[T]{Items: items, Total: total})
}
