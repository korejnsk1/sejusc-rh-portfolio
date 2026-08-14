import { useState } from "react"
import { toast } from "sonner"
import { CheckCircle2, FileText, Loader2, LogOut } from "lucide-react"
import { useAuth } from "../../context/AuthContext"
import { authApi } from "../../lib/authApi"

export function AcceptTermsScreen() {
  const { user, logout, refreshUser } = useAuth()
  const [checked, setChecked] = useState(false)
  const [loading, setLoading] = useState(false)

  async function handleAccept() {
    if (!checked) {
      toast.error("Marque a confirmação de que leu o termo antes de continuar.")
      return
    }
    setLoading(true)
    try {
      await authApi.aceitarTermo()
      await refreshUser()
      toast.success("Termo aceito com sucesso.")
    } catch (error) {
      toast.error(error.message || "Não foi possível registrar o aceite.")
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

      <div className="relative z-10 w-full max-w-[560px]">
        <div className="w-full rounded-[28px] border border-slate-100 bg-white p-8 shadow-[0_24px_60px_-12px_rgba(15,23,42,0.15)] sm:p-10">
          <div className="mb-6 flex items-center gap-3">
            <div className="flex h-11 w-11 flex-shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br from-sky-500 to-blue-700 text-white shadow-[0_8px_16px_rgba(7,89,133,0.3)]">
              <FileText size={22} />
            </div>
            <div className="flex flex-col leading-tight">
              <span className="bg-gradient-to-r from-sky-700 to-blue-600 bg-clip-text font-heading text-[19px] font-black tracking-wide text-transparent">
                Termo de uso
              </span>
              <span className="font-heading text-[11px] font-bold tracking-wider text-slate-400">
                SEJUSC — RECURSOS HUMANOS
              </span>
            </div>
          </div>

          <h1 className="mb-1 font-heading text-2xl font-extrabold text-slate-900">Antes de continuar</h1>
          <p className="mb-5 text-[13.5px] text-slate-500">
            {user?.name ? `Olá, ${user.name}. ` : ""}
            Leia o termo de uso e responsabilidade abaixo para acessar o sistema.
          </p>

          <div className="mb-5 max-h-64 overflow-y-auto rounded-2xl border border-slate-200 bg-slate-50/70 p-4 text-[13px] leading-relaxed text-slate-600">
            <p className="mb-2 font-bold text-amber-700">
              ⚠️ Texto provisório — substituir pelo termo de uso oficial da SEJUSC antes de ir pra produção.
            </p>
            <p className="mb-2">
              Este sistema contém dados pessoais e sensíveis de servidores e estagiários da Secretaria (CPF, dados
              bancários, endereço, entre outros), protegidos nos termos da Lei Geral de Proteção de Dados (Lei nº
              13.709/2018).
            </p>
            <p className="mb-2">
              Ao aceitar este termo, você declara estar ciente de que o acesso a esses dados deve se limitar
              estritamente às suas atribuições funcionais, que toda ação realizada no sistema fica registrada e
              vinculada à sua conta (auditoria), e que o compartilhamento de sua senha ou o uso indevido das
              informações aqui disponíveis pode configurar falta funcional e infração à legislação vigente.
            </p>
            <p>
              Em caso de dúvidas sobre o tratamento de dados neste sistema, procure a Gerência de Tecnologia da
              Informação (GTI).
            </p>
          </div>

          <label className="mb-5 flex cursor-pointer items-start gap-2.5 text-[13px] text-slate-600">
            <input
              type="checkbox"
              checked={checked}
              onChange={(event) => setChecked(event.target.checked)}
              className="mt-0.5 h-4 w-4 flex-shrink-0 accent-sky-600"
            />
            Li e estou de acordo com o termo de uso e responsabilidade acima.
          </label>

          <button
            type="button"
            disabled={loading}
            onClick={handleAccept}
            className="flex w-full items-center justify-center gap-2 rounded-2xl bg-gradient-to-r from-sky-600 to-blue-700 py-3.5 font-heading text-[15px] font-bold text-white shadow-[0_8px_20px_rgba(7,89,133,0.3)] transition-all duration-150 hover:shadow-[0_12px_24px_rgba(7,89,133,0.4)] active:scale-[0.98] disabled:cursor-not-allowed disabled:opacity-70"
          >
            {loading ? <Loader2 size={18} className="animate-spin" /> : <CheckCircle2 size={18} />}
            {loading ? "Registrando..." : "Aceitar e continuar"}
          </button>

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
