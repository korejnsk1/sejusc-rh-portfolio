import { useState } from "react"
import { Navigate, Link, useLocation, useNavigate } from "react-router-dom"
import { Eye, EyeOff, Landmark, LogIn, Loader2, Users } from "lucide-react"
import { toast } from "sonner"
import { useAuth } from "../context/AuthContext"
import { useHistory } from "../context/HistoryContext"
import { RecoveryModal } from "../components/auth/RecoveryModal"
import { maskCPF, onlyDigits } from "../lib/masks"

const LOGIN_FIELD_WRAP =
  "flex items-center gap-3 rounded-2xl border border-slate-200 bg-slate-50/70 px-4 transition-all duration-150 focus-within:border-sky-400 focus-within:bg-white focus-within:ring-4 focus-within:ring-sky-100"

const LOGIN_FIELD_LABEL = "w-11 flex-shrink-0 text-[13px] font-bold text-slate-500"

const LOGIN_FIELD_INPUT =
  "min-w-0 flex-1 border-0 bg-transparent py-3.5 font-sans text-sm text-slate-900 outline-none placeholder:text-slate-400"

export function Login() {
  const { isAuthenticated, login } = useAuth()
  const { logEvent } = useHistory()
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
    try {
      const loggedUser = await login(cpf, password)
      logEvent({
        type: "login",
        title: "Login realizado",
        description: "Acesso ao sistema via CPF.",
        actor: loggedUser.name,
      })
      toast.success("Login realizado com sucesso.")
      navigate(from, { replace: true })
    } catch (error) {
      toast.error(error.message || "Não foi possível entrar. Verifique CPF e senha.")
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="relative flex min-h-svh flex-col items-center justify-center overflow-hidden bg-gradient-to-br from-sky-50 via-white to-blue-50 p-4">
      <div
        aria-hidden
        className="pointer-events-none absolute -top-32 -left-32 h-80 w-80 rounded-full bg-gradient-to-br from-sky-300/40 to-blue-400/30 blur-3xl"
      />
      <div
        aria-hidden
        className="pointer-events-none absolute -right-32 -bottom-32 h-96 w-96 rounded-full bg-gradient-to-tr from-blue-300/30 to-sky-200/40 blur-3xl"
      />
      <div
        aria-hidden
        className="pointer-events-none absolute top-1/3 right-1/4 h-64 w-64 rounded-full bg-gradient-to-br from-cyan-200/25 to-sky-300/25 blur-3xl"
      />

      <div className="relative z-10 w-full max-w-[420px]">
        <div className="w-full rounded-[28px] border border-slate-100 bg-white p-8 shadow-[0_24px_60px_-12px_rgba(15,23,42,0.15)] sm:p-10">
          <div className="mb-6 flex items-center gap-3">
            <div className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br from-sky-500 to-blue-700 text-white shadow-[0_8px_16px_rgba(7,89,133,0.3)]">
              <Landmark size={22} />
            </div>
            <div className="flex flex-col leading-tight">
              <span className="bg-gradient-to-r from-sky-700 to-blue-600 bg-clip-text font-heading text-[19px] font-black tracking-wide text-transparent">
                SEJUSC
              </span>
              <span className="font-heading text-[11px] font-bold tracking-wider text-slate-400">
                RECURSOS HUMANOS
              </span>
            </div>
          </div>

          <h1 className="mb-1 font-heading text-2xl font-extrabold text-slate-900">Bem-vindo</h1>
          <p className="mb-7 text-[13.5px] text-slate-500">Entre com seu CPF e senha para acessar o sistema</p>

          <form className="flex flex-col gap-4.5" onSubmit={handleSubmit}>
            <div className={LOGIN_FIELD_WRAP}>
              <span id="login-cpf-label" className={LOGIN_FIELD_LABEL}>
                CPF
              </span>
              <span className="h-5 w-px flex-shrink-0 bg-slate-200" aria-hidden />
              <input
                type="text"
                inputMode="numeric"
                placeholder="000.000.000-00"
                value={cpf}
                onChange={(event) => setCpf(maskCPF(event.target.value))}
                autoComplete="username"
                aria-labelledby="login-cpf-label"
                className={LOGIN_FIELD_INPUT}
              />
            </div>

            <div className={LOGIN_FIELD_WRAP}>
              <span id="login-password-label" className={LOGIN_FIELD_LABEL}>
                Senha
              </span>
              <span className="h-5 w-px flex-shrink-0 bg-slate-200" aria-hidden />
              <input
                type={showPassword ? "text" : "password"}
                placeholder="••••••••"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="current-password"
                aria-labelledby="login-password-label"
                className={LOGIN_FIELD_INPUT}
              />
              <button
                type="button"
                className="flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-slate-400 transition-colors hover:text-slate-600"
                onClick={() => setShowPassword((v) => !v)}
                aria-label={showPassword ? "Ocultar senha" : "Mostrar senha"}
              >
                {showPassword ? <EyeOff size={17} /> : <Eye size={17} />}
              </button>
            </div>

            <button
              type="submit"
              disabled={loading}
              className="mt-1.5 flex items-center justify-center gap-2 rounded-2xl bg-gradient-to-r from-sky-600 to-blue-700 py-3.5 font-heading text-[15px] font-bold text-white shadow-[0_8px_20px_rgba(7,89,133,0.3)] transition-all duration-150 hover:shadow-[0_12px_24px_rgba(7,89,133,0.4)] active:scale-[0.98] disabled:cursor-not-allowed disabled:opacity-70"
            >
              {loading ? <Loader2 size={18} className="animate-spin" /> : <LogIn size={18} />}
              {loading ? "Entrando..." : "Entrar"}
            </button>
          </form>

          <div className="mt-4.5 text-center">
            <button
              type="button"
              className="border-0 bg-transparent p-0 text-[13px] font-semibold text-sky-700 hover:underline"
              onClick={() => setRecoveryOpen(true)}
            >
              Esqueceu sua senha? Recuperar acesso
            </button>
          </div>
        </div>

        <footer className="mt-6 flex flex-col items-center gap-3 text-center">
          <Link
            to="/equipe"
            className="flex items-center gap-1.5 text-[13px] font-semibold text-sky-700 no-underline hover:underline"
          >
            <Users size={15} />
            Conheça nossa equipe
          </Link>
          <p className="text-xs font-medium text-slate-400">SEJUSC-RH — Sistema de Gestão de Recursos Humanos</p>
          <span className="rounded-full border border-slate-200 bg-white/80 px-2.5 py-1 text-[11px] font-semibold text-slate-500 backdrop-blur-sm">
            v1.0.0
          </span>
        </footer>
      </div>

      <RecoveryModal open={recoveryOpen} onClose={() => setRecoveryOpen(false)} />
    </div>
  )
}
