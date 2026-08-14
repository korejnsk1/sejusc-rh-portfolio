import {
  Building2,
  CalendarCheck,
  CalendarDays,
  KeyRound,
  LogIn,
  LogOut,
  UserCog,
  UserMinus,
  UserPlus,
} from "lucide-react"
import { Card } from "../components/ui/Card"
import { useHistory } from "../context/HistoryContext"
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
  muted: "bg-[var(--color-surface-alt)] text-[var(--color-text-muted)]",
  secondary: STATUS_BADGE_SECONDARY,
}

const TYPE_META = {
  employee_added: { icon: UserPlus, tone: "success" },
  user_added: { icon: UserPlus, tone: "success" },
  employee_updated: { icon: UserCog, tone: "warning" },
  user_updated: { icon: UserCog, tone: "warning" },
  employee_removed: { icon: UserMinus, tone: "danger" },
  login: { icon: LogIn, tone: "info" },
  logout: { icon: LogOut, tone: "muted" },
  access_recovery: { icon: KeyRound, tone: "warning" },
  password_reset: { icon: KeyRound, tone: "success" },
  frequency: { icon: CalendarCheck, tone: "secondary" },
  holiday: { icon: CalendarDays, tone: "secondary" },
  sector_added: { icon: Building2, tone: "success" },
}

export function Historico() {
  const { events } = useHistory()

  return (
    <Card title="Histórico" description="Registro de atividades e alterações do sistema.">
      {events.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhuma atividade registrada ainda.</p>
      ) : (
        <ol className="m-0 flex list-none flex-col p-0">
          {events.map((event) => {
            const meta = TYPE_META[event.type] ?? TYPE_META.employee_updated
            const Icon = meta.icon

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
                    <span className="text-sm font-semibold text-[var(--color-text-h)]">{event.title}</span>
                    <time
                      className="flex-shrink-0 text-xs whitespace-nowrap text-[var(--color-text-muted)]"
                      title={new Date(event.timestamp).toLocaleString("pt-BR")}
                    >
                      {formatRelativeTime(event.timestamp)}
                    </time>
                  </div>
                  <p className="my-0.5 text-[13px] leading-relaxed text-[var(--color-text)]">{event.description}</p>
                  <span className="text-xs font-semibold text-[var(--color-text-muted)]">{event.actor}</span>
                </div>
              </li>
            )
          })}
        </ol>
      )}
    </Card>
  )
}
