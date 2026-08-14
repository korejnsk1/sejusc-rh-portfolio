import { api, getRefreshToken, setAccessToken, setRefreshToken } from "./api"

function storeTokens(tokens) {
  setAccessToken(tokens?.access_token)
  setRefreshToken(tokens?.refresh_token)
  return tokens
}

function clearTokens() {
  setAccessToken(null)
  setRefreshToken(null)
}

export const authApi = {
  async login(cpf, senha) {
    const tokens = await api.post("/auth/login", { cpf, senha })
    return storeTokens(tokens)
  },
  async refresh() {
    const refreshToken = getRefreshToken()
    if (!refreshToken) throw new Error("Sessão expirada.")
    const tokens = await api.post("/auth/refresh", { refresh_token: refreshToken })
    return storeTokens(tokens)
  },
  me: () => api.get("/auth/me"),
  changePassword: (senhaAtual, senhaNova) => api.put("/auth/senha", { senha_atual: senhaAtual, senha_nova: senhaNova }),
  aceitarTermo: () => api.post("/auth/aceitar-termo", {}),
  async logout() {
    try {
      await api.post("/auth/logout", {})
    } catch {
      // best-effort: mesmo se a revogação no servidor falhar (rede, token
      // já expirado), o logout local sempre acontece — nunca deve travar
      // o usuário numa sessão que ele quer encerrar.
    } finally {
      clearTokens()
    }
  },
}
