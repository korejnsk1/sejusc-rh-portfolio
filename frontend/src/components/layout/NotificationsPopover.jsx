import { useEffect, useRef, useState } from "react"
import { Bell } from "lucide-react"
import { ICON_BUTTON } from "../../styles/uiClasses"

const NOTIFICATIONS = [
  { id: 1, title: "Novo funcionário cadastrado", time: "há 12 min", unread: true },
  { id: 2, title: "Solicitação de recuperação de acesso", time: "há 1 h", unread: true },
  { id: 3, title: "Frequência de hoje fechada", time: "há 3 h", unread: false },
  { id: 4, title: "Backup diário concluído", time: "ontem", unread: false },
]

export function NotificationsPopover() {
  const [open, setOpen] = useState(false)
  const containerRef = useRef(null)

  useEffect(() => {
    function handleClickOutside(event) {
      if (containerRef.current && !containerRef.current.contains(event.target)) {
        setOpen(false)
      }
    }
    function handleKeyDown(event) {
      if (event.key === "Escape") setOpen(false)
    }

    document.addEventListener("mousedown", handleClickOutside)
    window.addEventListener("keydown", handleKeyDown)
    return () => {
      document.removeEventListener("mousedown", handleClickOutside)
      window.removeEventListener("keydown", handleKeyDown)
    }
  }, [])

  const unreadCount = NOTIFICATIONS.filter((n) => n.unread).length

  return (
    <div className="relative" ref={containerRef}>
      <button
        type="button"
        className={`relative ${ICON_BUTTON}`}
        aria-label="Notificações"
        onClick={() => setOpen((v) => !v)}
      >
        <Bell size={18} />
        {unreadCount > 0 && (
          <span className="absolute top-1 right-1 flex h-[15px] min-w-[15px] items-center justify-center rounded-full bg-rose-500 px-1 text-[10px] leading-none font-bold text-white">
            {unreadCount}
          </span>
        )}
      </button>

      {open && (
        <div className="animate-scale-in absolute top-[calc(100%+10px)] right-0 z-[150] w-80 overflow-hidden rounded-2xl border border-[var(--color-border-light)] bg-[var(--color-surface)] shadow-[var(--shadow-pop)]">
          <div className="border-b border-[var(--color-border-light)] px-4 py-3.5 font-heading text-sm font-bold text-[var(--color-text-h)]">
            Notificações
          </div>
          <div className="max-h-80 overflow-y-auto">
            {NOTIFICATIONS.map((notification) => (
              <div
                key={notification.id}
                className={`flex items-start gap-2.5 border-b border-[var(--color-border-light)] px-4 py-3 transition-colors last:border-b-0 ${
                  notification.unread ? "bg-sky-800/5 dark:bg-sky-400/10" : ""
                }`}
              >
                <span
                  className={`mt-[5px] h-[7px] w-[7px] flex-shrink-0 rounded-full ${
                    notification.unread ? "bg-sky-700 dark:bg-sky-400" : "bg-transparent"
                  }`}
                />
                <div className="flex min-w-0 flex-col gap-0.5">
                  <span className="text-[13px] font-semibold text-[var(--color-text-h)]">{notification.title}</span>
                  <span className="text-xs text-[var(--color-text-muted)]">{notification.time}</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}
