import { api, toQuery } from "./api"

// Setores — leitura livre, escrita só admin/rh (ver API.md). Sem DELETE:
// "remover" um setor é desativá-lo (ativo:false) via PUT, que exige nome+
// ativo juntos (substituição completa, não é patch parcial).
export const setoresApi = {
  list: (ativo) => api.get(`/setores${toQuery({ ativo })}`),
  create: (payload) => api.post("/setores", payload),
  update: (id, payload) => api.put(`/setores/${id}`, payload),
}
