import { api, toQuery } from "./api"

// Feriados — leitura livre, escrita só admin/rh (ver API.md). Não existe
// PUT: só criar novo registro ou excluir o existente.
export const feriadosApi = {
  list: (ano) => api.get(`/feriados${toQuery({ ano })}`),
  create: (payload) => api.post("/feriados", payload),
  remove: (id) => api.delete(`/feriados/${id}`),
}
