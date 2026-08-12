import { Calendar } from "lucide-react"
import { useNavigate } from "react-router-dom"
import { NotificationsPopover } from "./NotificationsPopover"
import "./header.css"

export function Header({ title }) {
  const navigate = useNavigate()

  return (
    <header className="header">
      <h1 className="header-title">{title}</h1>
      <div className="header-actions">
        <button
          type="button"
          className="icon-btn"
          aria-label="Calendário"
          onClick={() => navigate("/calendario")}
        >
          <Calendar size={18} />
        </button>
        <NotificationsPopover />
      </div>
    </header>
  )
}
