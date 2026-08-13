import { createContext, useCallback, useContext, useState } from "react"
import { seedEmployees } from "../data/employees"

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

function pickDemoEmployee(cpf) {
  const digits = cpf.replace(/\D/g, "")
  const sum = digits.split("").reduce((acc, digit) => acc + Number(digit), 0)
  return seedEmployees[sum % seedEmployees.length]
}

export function AuthProvider({ children }) {
  const [user, setUser] = useState(readStoredUser)

  const login = useCallback((cpf) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        const employee = pickDemoEmployee(cpf)
        const nextUser = { cpf, name: employee.name, id: employee.id }
        localStorage.setItem(STORAGE_KEY, JSON.stringify(nextUser))
        setUser(nextUser)
        resolve(nextUser)
      }, 800)
    })
  }, [])

  const logout = useCallback(() => {
    localStorage.removeItem(STORAGE_KEY)
    setUser(null)
  }, [])

  return (
    <AuthContext.Provider value={{ user, isAuthenticated: !!user, login, logout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error("useAuth must be used within AuthProvider")
  return ctx
}
