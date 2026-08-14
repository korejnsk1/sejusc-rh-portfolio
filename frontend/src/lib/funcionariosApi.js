import { api, toQuery } from "./api"

// Funcionários — leitura livre (qualquer papel autenticado), escrita só
// admin/rh (ver API.md). PUT é substituição completa do objeto inteiro,
// não um patch parcial.
export const funcionariosApi = {
  list: (params) => api.get(`/funcionarios${toQuery(params)}`),
  get: (id) => api.get(`/funcionarios/${id}`),
  create: (payload) => api.post("/funcionarios", payload),
  update: (id, payload) => api.put(`/funcionarios/${id}`, payload),
  remove: (id) => api.delete(`/funcionarios/${id}`),
  restore: (id) => api.post(`/funcionarios/${id}/restaurar`),

  beneficiarios: {
    list: (funcionarioId) => api.get(`/funcionarios/${funcionarioId}/beneficiarios`),
    create: (funcionarioId, payload) => api.post(`/funcionarios/${funcionarioId}/beneficiarios`, payload),
    remove: (funcionarioId, beneficiarioId) =>
      api.delete(`/funcionarios/${funcionarioId}/beneficiarios/${beneficiarioId}`),
  },
  ferias: {
    list: (funcionarioId) => api.get(`/funcionarios/${funcionarioId}/ferias`),
    create: (funcionarioId, payload) => api.post(`/funcionarios/${funcionarioId}/ferias`, payload),
    remove: (funcionarioId, feriasId) => api.delete(`/funcionarios/${funcionarioId}/ferias/${feriasId}`),
  },
  transferencias: {
    list: (funcionarioId) => api.get(`/funcionarios/${funcionarioId}/transferencias`),
    create: (funcionarioId, payload) => api.post(`/funcionarios/${funcionarioId}/transferencias`, payload),
    remove: (funcionarioId, transferenciaId) =>
      api.delete(`/funcionarios/${funcionarioId}/transferencias/${transferenciaId}`),
  },
}
