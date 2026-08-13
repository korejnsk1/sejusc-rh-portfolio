import { Calendar, Search } from "lucide-react"
import { useNavigate } from "react-router-dom"
import { NotificationsPopover } from "./NotificationsPopover"
import { ICON_BUTTON } from "../../styles/uiClasses"

export function Header({ title, onOpenSearch }) {
  const navigate = useNavigate()

  return (
    <header className="flex h-16 flex-shrink-0 items-center justify-between border-b border-[var(--color-border)] bg-[var(--color-surface)] px-6 shadow-[0_1px_3px_rgba(2,32,71,0.06)]">
      <h1 className="flex-shrink-0 font-heading text-[19px] font-bold text-[var(--color-text-h)]">{title}</h1>

      <div className="hidden min-w-0 flex-1 justify-center sm:flex">
        <button
          type="button"
          onClick={onOpenSearch}
          className="flex w-full max-w-[360px] items-center gap-2 rounded-xl border border-[var(--color-border)] bg-[var(--color-surface-alt)] px-3 py-2 text-left text-[13px] text-[var(--color-text-muted)] transition-colors hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text)]"
        >
          <Search size={16} />
          <span className="flex-1 truncate">Buscar funcionário</span>
          <kbd className="hidden flex-shrink-0 rounded border border-[var(--color-border)] bg-[var(--color-surface)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--color-text-muted)] md:inline">
            Ctrl K
          </kbd>
        </button>
      </div>

      <div className="flex flex-shrink-0 items-center gap-2">
        <button type="button" className={ICON_BUTTON} aria-label="Calendário" onClick={() => navigate("/calendario")}>
          <Calendar size={18} />
        </button>
        <NotificationsPopover />
      </div>
    </header>
  )
}
