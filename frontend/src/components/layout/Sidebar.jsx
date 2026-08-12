import { useEffect, useState } from "react"
import { NavLink, useLocation } from "react-router-dom"
import {
  Calendar,
  CalendarCheck,
  ChevronDown,
  History,
  KeyRound,
  Landmark,
  LayoutDashboard,
  LogOut,
  Moon,
  Settings,
  ShieldCheck,
  Sun,
  UserCog,
  Users,
} from "lucide-react"
import { toast } from "sonner"
import { useAuth } from "../../context/AuthContext"
import { useTheme } from "../../context/ThemeContext"
import { useHistory } from "../../context/HistoryContext"
import { Switch } from "../ui/Switch"

const NAV_ITEMS = [
  { to: "/", label: "Dashboard", icon: LayoutDashboard, end: true },
  { to: "/frequencia", label: "Frequência", icon: CalendarCheck },
  { to: "/funcionarios", label: "Funcionários", icon: Users },
  { to: "/calendario", label: "Calendário", icon: Calendar },
  { to: "/historico", label: "Histórico", icon: History },
]

const ADMIN_ITEMS = [
  { to: "/administracao/usuarios", label: "Gerenciamento de Usuários", icon: UserCog },
  { to: "/administracao/senhas", label: "Redefinições de Senha", icon: KeyRound },
  { to: "/administracao/auditoria", label: "Auditoria", icon: ShieldCheck },
  { to: "/administracao/configuracoes", label: "Configuração", icon: Settings },
]

const NAV_LINK_BASE =
  "flex items-center justify-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium text-slate-400 no-underline transition-colors hover:bg-white/5 hover:text-white md:justify-start"
const NAV_LINK_ACTIVE = "bg-sky-800/20 font-bold text-sky-400"

const SUB_LINK_BASE =
  "flex items-center gap-2.5 rounded-lg py-2 pr-3 pl-[34px] text-[13px] font-medium text-slate-400 no-underline transition-colors hover:bg-white/5 hover:text-white"

function navLinkClass({ isActive }) {
  return [NAV_LINK_BASE, isActive && NAV_LINK_ACTIVE].filter(Boolean).join(" ")
}

function subLinkClass({ isActive }) {
  return [SUB_LINK_BASE, isActive && NAV_LINK_ACTIVE].filter(Boolean).join(" ")
}

export function Sidebar() {
  const { user, logout } = useAuth()
  const { theme, toggleTheme } = useTheme()
  const { logEvent } = useHistory()
  const location = useLocation()

  const isAdminRoute = location.pathname.startsWith("/administracao")
  const [adminOpen, setAdminOpen] = useState(isAdminRoute)

  useEffect(() => {
    if (isAdminRoute) setAdminOpen(true)
  }, [isAdminRoute])

  function handleLogout() {
    logEvent({
      type: "logout",
      title: "Sessão encerrada",
      description: "Logout manual do sistema.",
      actor: user?.name ?? "Usuário",
    })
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
    <aside className="flex h-full w-[72px] flex-shrink-0 flex-col gap-1 overflow-y-auto bg-slate-900 px-2.5 pb-5 md:w-[260px] md:px-3.5">
      <div>
        <div className="mb-2 flex h-16 flex-shrink-0 items-center gap-2.5 border-b border-slate-800 px-2">
          <div className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full bg-sky-800 text-white">
            <Landmark size={18} />
          </div>
          <div className="hidden flex-col leading-tight md:flex">
            <span className="font-heading text-[15px] font-extrabold text-white">SEJUSC</span>
            <span className="font-heading text-[11px] font-semibold tracking-wide text-slate-400">RH</span>
          </div>
        </div>

        <span className="hidden px-3 pt-3 pb-2 text-[11px] font-bold tracking-wider text-slate-500 uppercase md:block">
          Menu
        </span>

        <nav className="flex flex-col gap-0.5">
          {NAV_ITEMS.map(({ to, label, icon: Icon, end }) => (
            <NavLink key={to} to={to} end={end} className={navLinkClass}>
              <Icon size={18} />
              <span className="hidden md:inline">{label}</span>
            </NavLink>
          ))}

          <button
            type="button"
            className={[NAV_LINK_BASE, "w-full cursor-pointer border-0 bg-transparent", isAdminRoute && NAV_LINK_ACTIVE]
              .filter(Boolean)
              .join(" ")}
            onClick={() => setAdminOpen((v) => !v)}
          >
            <ShieldCheck size={18} />
            <span className="hidden md:inline">Administração</span>
            <ChevronDown
              size={16}
              className={`ml-auto hidden flex-shrink-0 transition-transform md:block ${adminOpen ? "rotate-180" : ""}`}
            />
          </button>

          <div
            className={`hidden flex-col gap-0.5 overflow-hidden transition-[max-height] duration-200 md:flex ${
              adminOpen ? "max-h-60" : "max-h-0"
            }`}
          >
            {ADMIN_ITEMS.map(({ to, label, icon: Icon }) => (
              <NavLink key={to} to={to} className={subLinkClass}>
                <Icon size={16} />
                <span className="hidden md:inline">{label}</span>
              </NavLink>
            ))}
          </div>
        </nav>
      </div>

      <div className="mt-auto flex flex-col gap-0.5 border-t border-slate-800 pt-3">
        {user?.name && (
          <div className="flex items-center justify-center gap-2.5 px-2.5 py-2 md:justify-start">
            <span className="flex h-[30px] w-[30px] flex-shrink-0 items-center justify-center rounded-full bg-sky-800 font-heading text-xs font-bold text-white">
              {initials}
            </span>
            <span className="hidden truncate text-[13px] font-semibold text-white md:inline">{user.name}</span>
          </div>
        )}

        <div className="flex items-center justify-center gap-2.5 px-2.5 py-2 md:justify-start">
          <span className="hidden flex-shrink-0 items-center text-slate-400 md:flex">
            {theme === "dark" ? <Moon size={16} /> : <Sun size={16} />}
          </span>
          <span className="hidden flex-1 text-[13px] font-medium text-slate-400 md:inline">Tema escuro</span>
          <Switch checked={theme === "dark"} onChange={toggleTheme} />
        </div>

        <button
          type="button"
          className="mt-1 flex items-center justify-center gap-3 rounded-lg px-2.5 py-2.5 text-sm font-medium text-slate-400 transition-colors hover:bg-rose-500/10 hover:text-rose-300 md:justify-start"
          onClick={handleLogout}
        >
          <LogOut size={16} />
          <span className="hidden md:inline">Sair</span>
        </button>
      </div>
    </aside>
  )
}
