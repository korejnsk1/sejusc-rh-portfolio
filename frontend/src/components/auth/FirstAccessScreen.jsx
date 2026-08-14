import { useState } from "react"
import { Eye, EyeOff, KeyRound, Loader2, LogOut, ShieldCheck } from "lucide-react"
import { toast } from "sonner"
import { useAuth } from "../../context/AuthContext"
import { authApi } from "../../lib/authApi"

const FIELD_WRAP =
  "flex items-center gap-3 rounded-2xl border border-slate-200 bg-slate-50/70 px-4 transition-all duration-150 focus-within:border-sky-400 focus-within:bg-white focus-within:ring-4 focus-within:ring-sky-100"

const FIELD_LABEL = "flex flex-col gap-1.5 text-[13px] font-bold text-slate-600"

const FIELD_INPUT =
  "min-w-0 flex-1 border-0 bg-transparent py-3.5 font-sans text-sm text-slate-900 outline-none placeholder:text-slate-400"

const initialState = { senhaAtual: "", senha: "", confirmarSenha: "" }

export function FirstAccessScreen() {
  const { user, logout, refreshUser } = useAuth()
  const [form, setForm] = useState(initialState)
  const [showPassword, setShowPassword] = useState(false)
  const [loading, setLoading] = useState(false)

  async function handleSubmit(event) {
    event.preventDefault()

    if (!form.senhaAtual) {
      toast.error("Informe a senha temporária que você recebeu.")
      return
    }
    if (form.senha.length < 8) {
      toast.error("A nova senha deve ter ao menos 8 caracteres.")
      return
    }
    if (form.senha !== form.confirmarSenha) {
      toast.error("As senhas não coincidem.")
      return
    }

    setLoading(true)
    try {
      await authApi.changePassword(form.senhaAtual, form.senha)
      await refreshUser()
      toast.success("Senha redefinida com sucesso.")
    } catch (error) {
      toast.error(error.message || "Não foi possível redefinir a senha.")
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

      <div className="relative z-10 w-full max-w-[420px]">
        <div className="w-full rounded-[28px] border border-slate-100 bg-white p-8 shadow-[0_24px_60px_-12px_rgba(15,23,42,0.15)] sm:p-10">
          <div className="mb-6 flex items-center gap-3">
            <div className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br from-sky-500 to-blue-700 text-white shadow-[0_8px_16px_rgba(7,89,133,0.3)]">
              <ShieldCheck size={22} />
            </div>
            <div className="flex flex-col leading-tight">
              <span className="bg-gradient-to-r from-sky-700 to-blue-600 bg-clip-text font-heading text-[19px] font-black tracking-wide text-transparent">
                Primeiro acesso
              </span>
              <span className="font-heading text-[11px] font-bold tracking-wider text-slate-400">
                SEJUSC — RECURSOS HUMANOS
              </span>
            </div>
          </div>

          <h1 className="mb-1 font-heading text-2xl font-extrabold text-slate-900">Defina sua senha</h1>
          <p className="mb-7 text-[13.5px] text-slate-500">
            {user?.name ? `Olá, ${user.name}. ` : ""}
            Por segurança, você precisa trocar a senha temporária antes de continuar.
          </p>

          <form className="flex flex-col gap-4.5" onSubmit={handleSubmit}>
            <label className={FIELD_LABEL}>
              <span>Senha temporária</span>
              <div className={FIELD_WRAP}>
                <input
                  type={showPassword ? "text" : "password"}
                  placeholder="A senha que o administrador te passou"
                  value={form.senhaAtual}
                  onChange={(event) => setForm((f) => ({ ...f, senhaAtual: event.target.value }))}
                  autoComplete="current-password"
                  className={FIELD_INPUT}
                />
              </div>
            </label>

            <label className={FIELD_LABEL}>
              <span>Senha</span>
              <div className={FIELD_WRAP}>
                <input
                  type={showPassword ? "text" : "password"}
                  placeholder="Mínimo de 8 caracteres"
                  value={form.senha}
                  onChange={(event) => setForm((f) => ({ ...f, senha: event.target.value }))}
                  autoComplete="new-password"
                  className={FIELD_INPUT}
                />
              </div>
            </label>

            <label className={FIELD_LABEL}>
              <span>Repetir senha</span>
              <div className={FIELD_WRAP}>
                <input
                  type={showPassword ? "text" : "password"}
                  placeholder="Repita a nova senha"
                  value={form.confirmarSenha}
                  onChange={(event) => setForm((f) => ({ ...f, confirmarSenha: event.target.value }))}
                  autoComplete="new-password"
                  className={FIELD_INPUT}
                />
                <button
                  type="button"
                  className="flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-slate-400 transition-colors hover:text-slate-600"
                  onClick={() => setShowPassword((v) => !v)}
                  aria-label={showPassword ? "Ocultar senhas" : "Mostrar senhas"}
                >
                  {showPassword ? <EyeOff size={17} /> : <Eye size={17} />}
                </button>
              </div>
            </label>

            <button
              type="submit"
              disabled={loading}
              className="mt-1.5 flex items-center justify-center gap-2 rounded-2xl bg-gradient-to-r from-sky-600 to-blue-700 py-3.5 font-heading text-[15px] font-bold text-white shadow-[0_8px_20px_rgba(7,89,133,0.3)] transition-all duration-150 hover:shadow-[0_12px_24px_rgba(7,89,133,0.4)] active:scale-[0.98] disabled:cursor-not-allowed disabled:opacity-70"
            >
              {loading ? <Loader2 size={18} className="animate-spin" /> : <KeyRound size={18} />}
              {loading ? "Confirmando..." : "Confirmar"}
            </button>
          </form>

          <div className="mt-4.5 text-center">
            <button
              type="button"
              className="inline-flex items-center gap-1.5 border-0 bg-transparent p-0 text-[13px] font-semibold text-slate-400 hover:text-slate-600 hover:underline"
              onClick={logout}
            >
              <LogOut size={14} />
              Sair
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}
