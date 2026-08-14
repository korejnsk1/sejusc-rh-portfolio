import { useEffect, useState } from "react"
import { toast } from "sonner"
import { KeyRound, Loader2, LogIn, RotateCcw, ShieldCheck, UserCog, UserMinus, UserPlus } from "lucide-react"
import { Card } from "../components/ui/Card"
import { auditLogsApi } from "../lib/auditLogsApi"
import { formatRelativeTime } from "../lib/formatRelativeTime"
import {
  PLACEHOLDER_TEXT,
  STATUS_BADGE_SUCCESS,
  STATUS_BADGE_WARNING,
  STATUS_BADGE_DANGER,
  STATUS_BADGE_INFO,
  STATUS_BADGE_SECONDARY,
} from "../styles/uiClasses"

const TONE_CLASSES = {
  success: STATUS_BADGE_SUCCESS,
  warning: STATUS_BADGE_WARNING,
  danger: STATUS_BADGE_DANGER,
  info: STATUS_BADGE_INFO,
  secondary: STATUS_BADGE_SECONDARY,
}

const ACAO_META = {
  criar: { icon: UserPlus, tone: "success", label: "Criado" },
  atualizar: { icon: UserCog, tone: "warning", label: "Atualizado" },
  excluir: { icon: UserMinus, tone: "danger", label: "Excluído" },
  restaurar: { icon: RotateCcw, tone: "info", label: "Restaurado" },
  login: { icon: LogIn, tone: "info", label: "Login" },
  login_falhou: { icon: LogIn, tone: "danger", label: "Login falhou" },
  trocar_senha: { icon: KeyRound, tone: "warning", label: "Senha trocada" },
  resetar_senha: { icon: KeyRound, tone: "success", label: "Senha redefinida" },
  trocar_papel: { icon: ShieldCheck, tone: "secondary", label: "Papel alterado" },
}

const ENTIDADE_LABELS = {
  funcionario: "funcionário",
  estagiario: "estagiário",
  usuario: "usuário",
  beneficiario: "beneficiário",
  ferias: "férias",
  transferencia: "transferência",
  sessao: "sessão",
}

export function Historico() {
  const [events, setEvents] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    auditLogsApi
      .list({ limit: 50 })
      .then((data) => {
        if (!cancelled) setEvents(data?.items ?? [])
      })
      .catch((error) => {
        if (!cancelled) toast.error(error.message || "Não foi possível carregar o histórico.")
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <Card title="Histórico" description="Registro de atividades e alterações do sistema — mesma fonte da Auditoria.">
      {loading ? (
        <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
          <Loader2 size={18} className="animate-spin" />
          Carregando...
        </div>
      ) : events.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhuma atividade registrada ainda.</p>
      ) : (
        <ol className="m-0 flex list-none flex-col p-0">
          {events.map((event) => {
            const meta = ACAO_META[event.acao] ?? ACAO_META.atualizar
            const Icon = meta.icon
            const entidadeLabel = ENTIDADE_LABELS[event.entidade] ?? event.entidade

            return (
              <li
                key={event.id}
                className="relative flex gap-3.5 pb-6 before:absolute before:top-9 before:bottom-0 before:left-[17px] before:w-0.5 before:bg-[var(--color-border)] before:content-[''] last:pb-0 last:before:hidden"
              >
                <span
                  className={`z-1 flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full ${TONE_CLASSES[meta.tone]}`}
                >
                  <Icon size={16} />
                </span>
                <div className="min-w-0 flex-1 pt-1">
                  <div className="flex items-baseline justify-between gap-3">
                    <span className="text-sm font-semibold text-[var(--color-text-h)]">
                      {meta.label} · {entidadeLabel}
                    </span>
                    <time
                      className="flex-shrink-0 text-xs whitespace-nowrap text-[var(--color-text-muted)]"
                      title={new Date(event.created_at).toLocaleString("pt-BR")}
                    >
                      {formatRelativeTime(event.created_at)}
                    </time>
                  </div>
                  <p className="my-0.5 text-[13px] leading-relaxed text-[var(--color-text)]">{event.mensagem}</p>
                  <span className="text-xs font-semibold text-[var(--color-text-muted)]">
                    {event.usuario_nome || "Sistema"}
                  </span>
                </div>
              </li>
            )
          })}
        </ol>
      )}
    </Card>
  )
}
