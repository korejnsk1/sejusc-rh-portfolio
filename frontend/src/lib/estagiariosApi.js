import { api, toQuery } from "./api"

// Estagiários — leitura livre (qualquer papel autenticado), escrita só
// admin/rh (ver router.go). PUT é substituição completa, igual funcionarios.
// Único sub-recurso próprio é férias (dependentes/transferências continuam
// só de funcionários) — o outro aninhado é /estagiarios/{id}/documentos,
// que fica em documentosApi.js por ser compartilhado com funcionários.
export const estagiariosApi = {
  list: (params) => api.get(`/estagiarios${toQuery(params)}`),
  get: (id) => api.get(`/estagiarios/${id}`),
  create: (payload) => api.post("/estagiarios", payload),
  update: (id, payload) => api.put(`/estagiarios/${id}`, payload),
  remove: (id) => api.delete(`/estagiarios/${id}`),
  restore: (id) => api.post(`/estagiarios/${id}/restaurar`),

  ferias: {
    list: (estagiarioId) => api.get(`/estagiarios/${estagiarioId}/ferias`),
    create: (estagiarioId, payload) => api.post(`/estagiarios/${estagiarioId}/ferias`, payload),
    remove: (estagiarioId, feriasId) => api.delete(`/estagiarios/${estagiarioId}/ferias/${feriasId}`),
  },
}
