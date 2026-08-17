import { api } from "./api"

// Configurações globais do sistema — hoje só a URL do painel Power BI do
// Dashboard. Leitura livre (qualquer papel autenticado), escrita só admin
// (ver router.go).
export const configuracoesApi = {
  get: () => api.get("/configuracoes"),
  updatePainelBI: (painelBiUrl) => api.put("/configuracoes/painel-bi", { painel_bi_url: painelBiUrl }),
}
