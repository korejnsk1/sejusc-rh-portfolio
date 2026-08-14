import { createContext, useCallback, useContext, useState } from "react"
import { authApi } from "../lib/authApi"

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
    localStorage.removeItem(STORAGE_KEY)
    setUser(null)
  }, [])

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
