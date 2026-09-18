import { api, downloadFile, toQuery } from "./api"

// Frequência — gerar é admin/rh, baixar é qualquer papel autenticado (ver
// API.md, seção "Frequência"). ano/mes são opcionais em todas as rotas
// (padrão: mês/ano atuais do servidor).
export const frequenciaApi = {
  gerarPDF: (funcionarioId, params) => api.post(`/funcionarios/${funcionarioId}/frequencia/gerar${toQuery(params)}`),
  baixarPDF: (funcionarioId, params) => downloadFile(`/funcionarios/${funcionarioId}/frequencia${toQuery(params)}`),

  gerarZip: (params) => api.post(`/frequencia/zip${toQuery(params)}`),
  listZip: (params) => api.get(`/frequencia/zip${toQuery(params)}`),
  baixarZip: (id) => downloadFile(`/frequencia/zip/${id}`),

  // Espelham os métodos acima, mas pro período "21 a 20" de estagiário
  // (ver frequencia.PeriodoEstagiario no backend).
  gerarPDFEstagiario: (estagiarioId, params) => api.post(`/estagiarios/${estagiarioId}/frequencia/gerar${toQuery(params)}`),
  baixarPDFEstagiario: (estagiarioId, params) => downloadFile(`/estagiarios/${estagiarioId}/frequencia${toQuery(params)}`),
}
