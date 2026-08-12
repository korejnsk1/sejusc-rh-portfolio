import { NavLink } from "react-router-dom"
import { Calendar, CalendarCheck, History, LayoutDashboard, Users } from "lucide-react"
import "./sidebar.css"

const NAV_ITEMS = [
  { to: "/", label: "Dashboard", icon: LayoutDashboard, end: true },
  { to: "/frequencia", label: "Frequência", icon: CalendarCheck },
  { to: "/funcionarios", label: "Funcionários", icon: Users },
  { to: "/calendario", label: "Calendário", icon: Calendar },
  { to: "/historico", label: "Histórico", icon: History },
]

export function Sidebar() {
  return (
    <aside className="sidebar">
      <div className="sidebar-logo">SEJUSC-RH</div>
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
    </aside>
  )
}
