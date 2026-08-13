import { api } from "./api"

// Gestão de contas de acesso (usuarios) — distinto de funcionarios (dados
// de RH). Só admin pode chamar essas rotas (ver API.md — "Gestão de
// usuários (só admin)"); o backend responde 403 pra qualquer outro papel.
export const usuariosApi = {
  create: (payload) => api.post("/usuarios", payload),
}
