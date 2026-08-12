import { useEffect, useRef, useState } from "react"
import { Bell } from "lucide-react"
import "./notifications-popover.css"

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
    <div className="notifications" ref={containerRef}>
      <button
        type="button"
        className="icon-btn notifications-trigger"
        aria-label="Notificações"
        onClick={() => setOpen((v) => !v)}
      >
        <Bell size={18} />
        {unreadCount > 0 && <span className="notifications-badge">{unreadCount}</span>}
      </button>

      {open && (
        <div className="notifications-panel">
          <div className="notifications-header">Notificações</div>
          <div className="notifications-list">
            {NOTIFICATIONS.map((notification) => (
              <div key={notification.id} className={`notifications-item${notification.unread ? " unread" : ""}`}>
                <span className="notifications-dot" />
                <div className="notifications-item-text">
                  <span className="notifications-item-title">{notification.title}</span>
                  <span className="notifications-item-time">{notification.time}</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}
