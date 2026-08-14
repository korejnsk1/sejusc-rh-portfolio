import { api } from "./api"

// Gestão de contas de acesso (usuarios) — distinto de funcionarios (dados
// de RH). Só admin pode chamar essas rotas (ver API.md — "Gestão de
// usuários (só admin)"); o backend responde 403 pra qualquer outro papel.
export const usuariosApi = {
  list: () => api.get("/usuarios"),
  create: (payload) => api.post("/usuarios", payload),
  updateRoleStatus: (id, payload) => api.put(`/usuarios/${id}`, payload),
  resetPassword: (id, senhaTemporaria) => api.post(`/usuarios/${id}/resetar-senha`, { senha_temporaria: senhaTemporaria }),
}
