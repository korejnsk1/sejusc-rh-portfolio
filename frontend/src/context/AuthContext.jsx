import { createContext, useCallback, useContext, useEffect, useState } from "react"
import { toast } from "sonner"
import { authApi } from "../lib/authApi"
import { SESSION_EXPIRED_EVENT } from "../lib/api"

const AuthContext = createContext(null)
const STORAGE_KEY = "sejusc_auth_user"

function readStoredUser() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

// O backend devolve o usuário com chaves em português (nome, cpf, role...)
// — mapeado aqui para o formato { id, name, ... } que o resto do frontend
// (Sidebar, AccountMenu, telas de histórico) já espera.
function mapUsuario(usuario) {
  return {
    id: usuario.id,
    name: usuario.nome,
    cpf: usuario.cpf,
    matricula: usuario.matricula,
    role: usuario.role,
    cargo: usuario.cargo,
    ativo: usuario.ativo,
    primeiroAcesso: usuario.primeiro_acesso,
    termoAceito: usuario.termo_aceito,
    createdAt: usuario.created_at,
    updatedAt: usuario.updated_at,
  }
}

export function AuthProvider({ children }) {
  const [user, setUser] = useState(readStoredUser)

  const clearLocalSession = useCallback(() => {
    localStorage.removeItem(STORAGE_KEY)
    setUser(null)
  }, [])

  const login = useCallback(async (cpf, senha) => {
    await authApi.login(cpf, senha)
    const usuario = await authApi.me()
    const nextUser = mapUsuario(usuario)
    localStorage.setItem(STORAGE_KEY, JSON.stringify(nextUser))
    setUser(nextUser)
    return nextUser
  }, [])

  // Rehidrata o usuário a partir de /auth/me — usado depois da troca de
  // senha do primeiro acesso, pra pegar primeiro_acesso:false do backend
  // em vez de confiar num patch otimista local.
  const refreshUser = useCallback(async () => {
    const usuario = await authApi.me()
    const nextUser = mapUsuario(usuario)
    localStorage.setItem(STORAGE_KEY, JSON.stringify(nextUser))
    setUser(nextUser)
    return nextUser
  }, [])

  const logout = useCallback(() => {
    authApi.logout()
    clearLocalSession()
  }, [clearLocalSession])

  // api.js renova o access token sozinho em qualquer 401 (ver
  // request()/downloadFile() em lib/api.js). Esse evento só dispara
  // quando isso falha de verdade — refresh token expirado (>7 dias
  // parado) ou revogado (logout em outra aba) — ou seja, a sessão acabou
  // e não tem mais o que fazer localmente além de limpar e mandar pro
  // login (ProtectedRoute cuida do redirect assim que `user` vira null).
  useEffect(() => {
    function handleSessionExpired() {
      clearLocalSession()
      toast.error("Sua sessão expirou. Faça login novamente.")
    }
    window.addEventListener(SESSION_EXPIRED_EVENT, handleSessionExpired)
    return () => window.removeEventListener(SESSION_EXPIRED_EVENT, handleSessionExpired)
  }, [clearLocalSession])

  return (
    <AuthContext.Provider value={{ user, isAuthenticated: !!user, login, logout, refreshUser }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error("useAuth must be used within AuthProvider")
  return ctx
}
