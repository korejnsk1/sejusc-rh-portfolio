import { useEffect, useState } from "react"
import { NavLink, useLocation } from "react-router-dom"
import {
  Building2,
  Calendar,
  CalendarCheck,
  ChevronDown,
  FilePenLine,
  FileText,
  GraduationCap,
  History,
  KeyRound,
  Landmark,
  LayoutDashboard,
  LogOut,
  Moon,
  PanelLeftClose,
  PanelLeftOpen,
  Settings,
  ShieldCheck,
  Sun,
  UserCog,
  Users,
} from "lucide-react"
import { toast } from "sonner"
import { useAuth } from "../../context/AuthContext"
import { useTheme } from "../../context/ThemeContext"
import { Switch } from "../ui/Switch"
import { AccountMenu } from "../account/AccountMenu"

const NAV_ITEMS = [
  { to: "/", label: "Dashboard", icon: LayoutDashboard, end: true },
  { to: "/frequencia", label: "Frequência", icon: CalendarCheck },
  { to: "/funcionarios", label: "Funcionários", icon: Users },
  { to: "/estagiarios", label: "Estagiários", icon: GraduationCap },
  { to: "/documentos", label: "Gerar Documentos", icon: FilePenLine, roles: ["admin", "rh"] },
  { to: "/calendario", label: "Calendário", icon: Calendar },
  // Histórico usa a mesma fonte que Auditoria (/api/audit-logs), que no
  // backend é RequireRole(admin) — por isso ficou admin-only também,
  // ainda que a versão anterior (mock) fosse aberta pra secretaria.
  { to: "/historico", label: "Histórico", icon: History, roles: ["admin"] },
]

const ADMIN_ITEMS = [
  { to: "/administracao/usuarios", label: "Gerenciamento de Usuários", icon: UserCog },
  { to: "/administracao/setores", label: "Setores", icon: Building2 },
  { to: "/administracao/templates", label: "Templates de Documento", icon: FileText },
  { to: "/administracao/senhas", label: "Redefinições de Senha", icon: KeyRound },
  { to: "/administracao/auditoria", label: "Auditoria", icon: ShieldCheck },
  { to: "/administracao/configuracoes", label: "Configuração", icon: Settings },
]

const SIDEBAR_STORAGE_KEY = "sejusc_sidebar_collapsed"

const NAV_LINK_BASE =
  "flex items-center justify-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium text-slate-400 no-underline transition-all duration-150 hover:bg-white/5 hover:text-white active:scale-[0.98]"
const NAV_LINK_ACTIVE = "bg-sky-800/20 font-bold text-sky-400"

const SUB_LINK_BASE =
  "flex items-center gap-2.5 rounded-xl py-2 pr-3 pl-[34px] text-[13px] font-medium text-slate-400 no-underline transition-all duration-150 hover:bg-white/5 hover:text-white active:scale-[0.98]"

function makeNavLinkClass(showLabel) {
  return function navLinkClass({ isActive }) {
    return [NAV_LINK_BASE, showLabel && "md:justify-start", isActive && NAV_LINK_ACTIVE].filter(Boolean).join(" ")
  }
}

function subLinkClass({ isActive }) {
  return [SUB_LINK_BASE, isActive && NAV_LINK_ACTIVE].filter(Boolean).join(" ")
}

function readStoredCollapsed() {
  try {
    return localStorage.getItem(SIDEBAR_STORAGE_KEY) === "true"
  } catch {
    return false
  }
}

export function Sidebar() {
  const { user, logout } = useAuth()
  const { theme, toggleTheme } = useTheme()
  const location = useLocation()

  const isAdmin = user?.role === "admin"
  const isAdminRoute = location.pathname.startsWith("/administracao")
  const [adminOpen, setAdminOpen] = useState(isAdminRoute)
  const [collapsed, setCollapsed] = useState(readStoredCollapsed)
  const showLabel = !collapsed

  useEffect(() => {
    if (isAdminRoute) setAdminOpen(true)
  }, [isAdminRoute])

  useEffect(() => {
    try {
      localStorage.setItem(SIDEBAR_STORAGE_KEY, String(collapsed))
    } catch {
      // ignore storage errors
    }
  }, [collapsed])

  function handleLogout() {
    logout()
    toast("Sessão encerrada.")
  }

  const labelClass = showLabel ? "hidden md:inline" : "hidden"
  const flexLabelClass = showLabel ? "hidden md:flex" : "hidden"
  const blockLabelClass = showLabel ? "hidden md:block" : "hidden"
  const rowJustify = showLabel ? "md:justify-start" : ""

  return (
    <aside
      className={`relative flex h-full flex-shrink-0 flex-col gap-1 overflow-y-auto overflow-x-hidden bg-gradient-to-b from-slate-900 via-slate-900 to-[#050a16] px-2.5 pb-5 transition-[width] duration-300 ease-in-out ${
        showLabel ? "w-[72px] md:w-[260px] md:px-3.5" : "w-[72px] px-2.5"
      }`}
    >
      <div aria-hidden className="pointer-events-none absolute inset-0 -z-10 h-full overflow-hidden">
        <div className="absolute -top-24 -left-20 h-64 w-64 rounded-full bg-gradient-to-br from-sky-500/20 to-blue-600/10 blur-3xl" />
        <div className="absolute -bottom-32 -right-20 h-64 w-64 rounded-full bg-gradient-to-tr from-blue-600/10 to-sky-400/10 blur-3xl" />
      </div>

      <div className="relative">
        <div className="mb-2 flex h-16 flex-shrink-0 items-center justify-center gap-2.5 border-b border-slate-800 px-2 md:justify-start">
          {showLabel ? (
            <>
              <div className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full bg-sky-800 text-white">
                <Landmark size={18} />
              </div>
              <div className="hidden flex-col leading-tight md:flex">
                <span className="font-heading text-[15px] font-extrabold text-white whitespace-nowrap">SEJUSC</span>
                <span className="font-heading text-[11px] font-semibold tracking-wide text-slate-400 whitespace-nowrap">
                  RH
                </span>
              </div>
              <button
                type="button"
                className="ml-auto hidden h-8 w-8 flex-shrink-0 items-center justify-center rounded-lg text-slate-400 transition-all duration-150 hover:bg-white/5 hover:text-white active:scale-90 md:flex"
                onClick={() => setCollapsed((v) => !v)}
                aria-label="Recolher menu"
                title="Recolher menu"
              >
                <PanelLeftClose size={17} />
              </button>
            </>
          ) : (
            <button
              type="button"
              className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full bg-sky-800 text-white transition-all duration-150 hover:bg-sky-700 active:scale-90"
              onClick={() => setCollapsed((v) => !v)}
              aria-label="Expandir menu"
              title="Expandir menu"
            >
              <PanelLeftOpen size={18} />
            </button>
          )}
        </div>

        <span className={`${blockLabelClass} px-3 pt-3 pb-2 text-[11px] font-bold tracking-wider text-slate-500 uppercase`}>
          Menu
        </span>

        <nav className="flex flex-col gap-0.5">
          {NAV_ITEMS.filter((item) => !item.roles || item.roles.includes(user?.role)).map(
            ({ to, label, icon: Icon, end }) => (
              <NavLink key={to} to={to} end={end} className={makeNavLinkClass(showLabel)} title={showLabel ? undefined : label}>
                <Icon size={18} className="flex-shrink-0" />
                <span className={labelClass}>{label}</span>
              </NavLink>
            ),
          )}

          {isAdmin && (
            <>
              <button
                type="button"
                className={[
                  NAV_LINK_BASE,
                  rowJustify,
                  "w-full cursor-pointer border-0 bg-transparent",
                  isAdminRoute && NAV_LINK_ACTIVE,
                ]
                  .filter(Boolean)
                  .join(" ")}
                onClick={() => setAdminOpen((v) => !v)}
                title={showLabel ? undefined : "Administração"}
              >
                <ShieldCheck size={18} className="flex-shrink-0" />
                <span className={labelClass}>Administração</span>
                <ChevronDown
                  size={16}
                  className={`ml-auto flex-shrink-0 transition-transform duration-200 ${blockLabelClass} ${adminOpen ? "rotate-180" : ""}`}
                />
              </button>

              <div
                className={`flex flex-col gap-0.5 overflow-hidden transition-[max-height] duration-200 ${
                  showLabel ? "md:flex" : "hidden"
                } ${adminOpen ? "max-h-60" : "max-h-0"}`}
              >
                {ADMIN_ITEMS.map(({ to, label, icon: Icon }) => (
                  <NavLink key={to} to={to} className={subLinkClass}>
                    <Icon size={16} className="flex-shrink-0" />
                    <span className={labelClass}>{label}</span>
                  </NavLink>
                ))}
              </div>
            </>
          )}
        </nav>
      </div>

      <div className="mt-auto flex flex-col gap-0.5 border-t border-slate-800 pt-3">
        <AccountMenu showLabel={showLabel} rowJustify={rowJustify} />

        <div className={`flex items-center justify-center gap-2.5 px-2.5 py-2 ${rowJustify}`}>
          <span className={`${flexLabelClass} flex-shrink-0 items-center text-slate-400`}>
            {theme === "dark" ? <Moon size={16} /> : <Sun size={16} />}
          </span>
          <span className={`flex-1 text-[13px] font-medium text-slate-400 ${labelClass}`}>Tema escuro</span>
          <Switch checked={theme === "dark"} onChange={toggleTheme} />
        </div>

        <button
          type="button"
          className={`mt-1 flex items-center justify-center gap-3 rounded-xl px-2.5 py-2.5 text-sm font-medium text-slate-400 transition-all duration-150 hover:bg-rose-500/10 hover:text-rose-300 active:scale-[0.98] ${rowJustify}`}
          onClick={handleLogout}
          title={showLabel ? undefined : "Sair"}
        >
          <LogOut size={16} className="flex-shrink-0" />
          <span className={labelClass}>Sair</span>
        </button>
      </div>
    </aside>
  )
}
