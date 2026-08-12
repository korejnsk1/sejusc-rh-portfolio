import { Bell, LogOut, UserCircle } from "lucide-react"
import { toast } from "sonner"
import { useAuth } from "../../context/AuthContext"
import "./header.css"

export function Header({ title }) {
  const { user, logout } = useAuth()

  function handleLogout() {
    logout()
    toast("Sessão encerrada.")
  }

  return (
    <header className="header">
      <h1 className="header-title">{title}</h1>
      <div className="header-actions">
        <button type="button" className="icon-btn" aria-label="Notificações">
          <Bell size={18} />
        </button>
        <button type="button" className="icon-btn" aria-label="Perfil">
          <UserCircle size={20} />
        </button>
        {user?.cpf && <span className="header-user">{user.cpf}</span>}
        <button type="button" className="icon-btn" aria-label="Sair" onClick={handleLogout}>
          <LogOut size={18} />
        </button>
      </div>
    </header>
  )
}
