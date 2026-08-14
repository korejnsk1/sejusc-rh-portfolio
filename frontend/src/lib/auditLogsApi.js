import { api, toQuery } from "./api"

// Auditoria — só admin (RequireRole no backend). Alimenta tanto a página
// Auditoria (tabela completa) quanto Histórico (mesma fonte, outra
// visualização) — ver API.md, seção "Auditoria (só admin)".
export const auditLogsApi = {
  list: (params) => api.get(`/audit-logs${toQuery(params)}`),
}
