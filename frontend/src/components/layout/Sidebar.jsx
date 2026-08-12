import { NavLink } from "react-router-dom"
import {
  Calendar,
  CalendarCheck,
  History,
  Landmark,
  LayoutDashboard,
  LogOut,
  Moon,
  Sun,
  Users,
} from "lucide-react"
import { toast } from "sonner"
import { useAuth } from "../../context/AuthContext"
import { useTheme } from "../../context/ThemeContext"
import { Switch } from "../ui/Switch"
import "./sidebar.css"

const NAV_ITEMS = [
  { to: "/", label: "Dashboard", icon: LayoutDashboard, end: true },
  { to: "/frequencia", label: "Frequência", icon: CalendarCheck },
  { to: "/funcionarios", label: "Funcionários", icon: Users },
  { to: "/calendario", label: "Calendário", icon: Calendar },
  { to: "/historico", label: "Histórico", icon: History },
]

export function Sidebar() {
  const { user, logout } = useAuth()
  const { theme, toggleTheme } = useTheme()

  function handleLogout() {
    logout()
    toast("Sessão encerrada.")
  }

  const initials = user?.name
    ? user.name
        .split(" ")
        .map((part) => part[0])
        .slice(0, 2)
        .join("")
        .toUpperCase()
    : ""

  return (
    <aside className="sidebar">
      <div>
        <div className="sidebar-brand">
          <div className="sidebar-avatar">
            <Landmark size={18} />
          </div>
          <div className="sidebar-brand-text">
            <span className="sidebar-wordmark">SEJUSC</span>
            <span className="sidebar-wordmark-sub">RH</span>
          </div>
        </div>

        <span className="sidebar-section-label">Menu</span>

        <nav className="sidebar-nav">
          {NAV_ITEMS.map(({ to, label, icon: Icon, end }) => (
            <NavLink
              key={to}
              to={to}
              end={end}
              className={({ isActive }) => `sidebar-link${isActive ? " active" : ""}`}
            >
              <Icon size={18} />
              <span>{label}</span>
            </NavLink>
          ))}
        </nav>
      </div>

      <div className="sidebar-footer">
        {user?.name && (
          <div className="sidebar-user">
            <span className="sidebar-user-avatar">{initials}</span>
            <span className="sidebar-user-name">{user.name}</span>
          </div>
        )}

        <div className="sidebar-theme-row">
          <span className="sidebar-theme-icon">{theme === "dark" ? <Moon size={16} /> : <Sun size={16} />}</span>
          <span className="sidebar-theme-label">Tema escuro</span>
          <Switch checked={theme === "dark"} onChange={toggleTheme} />
        </div>

        <button type="button" className="sidebar-logout" onClick={handleLogout}>
          <LogOut size={16} />
          <span>Sair</span>
        </button>
      </div>
    </aside>
  )
}
