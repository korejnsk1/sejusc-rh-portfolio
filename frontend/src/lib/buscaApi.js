import { api, toQuery } from "./api"

// Busca global (funcionários + estagiários) — `q` é obrigatório no
// backend (400 se vazio), então o chamador nunca deve invocar isso com
// query vazia (ver CommandPalette.jsx).
export const buscaApi = {
  search: (q, limit) => api.get(`/busca${toQuery({ q, limit })}`),
}
