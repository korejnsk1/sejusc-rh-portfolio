import { useState } from "react"
import { Navigate, useLocation, useNavigate } from "react-router-dom"
import { Eye, EyeOff, IdCard, Landmark, Lock, LogIn, Loader2 } from "lucide-react"
import { toast } from "sonner"
import { useAuth } from "../context/AuthContext"
import { useHistory } from "../context/HistoryContext"
import { RecoveryModal } from "../components/auth/RecoveryModal"
import { maskCPF, onlyDigits } from "../lib/masks"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, FIELD_TOGGLE } from "../styles/uiClasses"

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
    const loggedUser = await login(cpf)
    setLoading(false)
    logEvent({
      type: "login",
      title: "Login realizado",
      description: "Acesso ao sistema via CPF.",
      actor: loggedUser.name,
    })
    toast.success("Login realizado com sucesso.")
    navigate(from, { replace: true })
  }

  return (
    <div className="relative flex min-h-svh items-center justify-center bg-gradient-to-br from-slate-900 to-sky-950 p-4">
      <div className="w-full max-w-[420px] rounded-[20px] border border-white/5 bg-white p-8 shadow-[0_24px_48px_rgba(0,0,0,0.35)] sm:p-10">
        <div className="mb-6 flex items-center gap-3">
          <div className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-full bg-sky-800 text-white shadow-[0_4px_10px_rgba(7,89,133,0.35)]">
            <Landmark size={22} />
          </div>
          <div className="flex flex-col leading-tight">
            <span className="font-heading text-[19px] font-black tracking-wide text-slate-900">SEJUSC</span>
            <span className="font-heading text-[11px] font-bold tracking-wider text-slate-400">
              RECURSOS HUMANOS
            </span>
          </div>
        </div>

        <h1 className="mb-1 font-heading text-2xl font-extrabold text-slate-900">Bem-vindo</h1>
        <p className="mb-7 text-[13.5px] text-slate-500">Entre com seu CPF e senha para acessar o sistema</p>

        <form className="flex flex-col gap-4.5" onSubmit={handleSubmit}>
          <label className={FIELD_LABEL}>
            <span>CPF</span>
            <div className={FIELD_WRAP}>
              <IdCard size={17} className="flex-shrink-0 text-slate-400" />
              <input
                type="text"
                inputMode="numeric"
                placeholder="000.000.000-00"
                value={cpf}
                onChange={(event) => setCpf(maskCPF(event.target.value))}
                autoComplete="username"
                className={FIELD_INPUT}
              />
            </div>
          </label>

          <label className={FIELD_LABEL}>
            <span>Senha</span>
            <div className={FIELD_WRAP}>
              <Lock size={17} className="flex-shrink-0 text-slate-400" />
              <input
                type={showPassword ? "text" : "password"}
                placeholder="••••••••"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="current-password"
                className={FIELD_INPUT}
              />
              <button
                type="button"
                className={FIELD_TOGGLE}
                onClick={() => setShowPassword((v) => !v)}
                aria-label={showPassword ? "Ocultar senha" : "Mostrar senha"}
              >
                {showPassword ? <EyeOff size={17} /> : <Eye size={17} />}
              </button>
            </div>
          </label>

          <button
            type="submit"
            disabled={loading}
            className="mt-1.5 flex items-center justify-center gap-2 rounded-lg bg-sky-800 py-3 font-heading text-[15px] font-bold text-white shadow-[0_8px_16px_rgba(7,89,133,0.25)] transition-[box-shadow,background-color] hover:bg-sky-900 hover:shadow-[0_12px_20px_rgba(7,89,133,0.35)] disabled:cursor-not-allowed disabled:opacity-70"
          >
            {loading ? <Loader2 size={18} className="animate-spin" /> : <LogIn size={18} />}
            {loading ? "Entrando..." : "Entrar"}
          </button>
        </form>

        <div className="mt-4.5 text-center">
          <button
            type="button"
            className="border-0 bg-transparent p-0 text-[13px] font-semibold text-sky-800 hover:underline"
            onClick={() => setRecoveryOpen(true)}
          >
            Esqueceu sua senha? Recuperar acesso
          </button>
        </div>

        <p className="mt-4 text-center text-xs text-slate-400">
          Ambiente de demonstração — qualquer CPF e senha funcionam.
        </p>

        <p className="mt-5 border-t border-slate-100 pt-5 text-center text-xs font-medium text-slate-400">
          SEJUSC-RH — Sistema de Gestão de Recursos Humanos
        </p>
      </div>

      <span className="fixed right-4 bottom-4 rounded-full border border-slate-200 bg-white/80 px-2.5 py-1 text-[11px] font-semibold text-slate-500 backdrop-blur-sm">
        v1.0.0
      </span>

      <RecoveryModal open={recoveryOpen} onClose={() => setRecoveryOpen(false)} />
    </div>
  )
}
