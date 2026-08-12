import { useState } from "react"
import { Navigate, useLocation, useNavigate } from "react-router-dom"
import { Eye, EyeOff, IdCard, Landmark, Lock, LogIn, Loader2 } from "lucide-react"
import { toast } from "sonner"
import { useAuth } from "../context/AuthContext"
import { RecoveryModal } from "../components/auth/RecoveryModal"
import { maskCPF, onlyDigits } from "../lib/masks"
import "../styles/form.css"
import "./login.css"

export function Login() {
  const { isAuthenticated, login } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()

  const [cpf, setCpf] = useState("")
  const [password, setPassword] = useState("")
  const [showPassword, setShowPassword] = useState(false)
  const [loading, setLoading] = useState(false)
  const [recoveryOpen, setRecoveryOpen] = useState(false)

  if (isAuthenticated) {
    return <Navigate to="/" replace />
  }

  const from = location.state?.from?.pathname ?? "/"

  async function handleSubmit(event) {
    event.preventDefault()

    if (onlyDigits(cpf).length !== 11 || !password) {
      toast.error("Informe um CPF válido e a senha.")
      return
    }

    setLoading(true)
    await login(cpf)
    setLoading(false)
    toast.success("Login realizado com sucesso.")
    navigate(from, { replace: true })
  }

  return (
    <div className="login-page" data-theme="light">
      <div className="login-card">
        <div className="login-brand">
          <div className="login-avatar">
            <Landmark size={22} />
          </div>
          <div className="login-brand-text">
            <span className="login-wordmark">SEJUSC</span>
            <span className="login-wordmark-sub">RECURSOS HUMANOS</span>
          </div>
        </div>

        <h1 className="login-heading">Bem-vindo</h1>
        <p className="login-subtitle">Entre com seu CPF e senha para acessar o sistema</p>

        <form className="login-form" onSubmit={handleSubmit}>
          <label className="field">
            <span>CPF</span>
            <div className="field-input">
              <IdCard size={17} />
              <input
                type="text"
                inputMode="numeric"
                placeholder="000.000.000-00"
                value={cpf}
                onChange={(event) => setCpf(maskCPF(event.target.value))}
                autoComplete="username"
              />
            </div>
          </label>

          <label className="field">
            <span>Senha</span>
            <div className="field-input">
              <Lock size={17} />
              <input
                type={showPassword ? "text" : "password"}
                placeholder="••••••••"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="current-password"
              />
              <button
                type="button"
                className="field-toggle"
                onClick={() => setShowPassword((v) => !v)}
                aria-label={showPassword ? "Ocultar senha" : "Mostrar senha"}
              >
                {showPassword ? <EyeOff size={17} /> : <Eye size={17} />}
              </button>
            </div>
          </label>

          <button type="submit" className="login-submit" disabled={loading}>
            {loading ? <Loader2 size={18} className="spin" /> : <LogIn size={18} />}
            {loading ? "Entrando..." : "Entrar"}
          </button>
        </form>

        <div className="login-recovery">
          <button type="button" onClick={() => setRecoveryOpen(true)}>
            Esqueceu sua senha? Recuperar acesso
          </button>
        </div>

        <p className="login-hint">Ambiente de demonstração — qualquer CPF e senha funcionam.</p>

        <p className="login-footer">SEJUSC-RH — Sistema de Gestão de Recursos Humanos</p>
      </div>

      <span className="login-version">v1.0.0</span>

      <RecoveryModal open={recoveryOpen} onClose={() => setRecoveryOpen(false)} />
    </div>
  )
}
