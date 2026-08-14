import { api, toQuery } from "./api"

// Estagiários — leitura livre (qualquer papel autenticado), escrita só
// admin/rh (ver router.go). PUT é substituição completa, igual funcionarios.
// Sem sub-recursos próprios (dependentes/férias/transferências são só de
// funcionários) — o único aninhado é /estagiarios/{id}/documentos, que fica
// em documentosApi.js por ser compartilhado com funcionários.
export const estagiariosApi = {
  list: (params) => api.get(`/estagiarios${toQuery(params)}`),
  get: (id) => api.get(`/estagiarios/${id}`),
  create: (payload) => api.post("/estagiarios", payload),
  update: (id, payload) => api.put(`/estagiarios/${id}`, payload),
  remove: (id) => api.delete(`/estagiarios/${id}`),
  restore: (id) => api.post(`/estagiarios/${id}/restaurar`),
}
