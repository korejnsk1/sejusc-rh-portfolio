import { useEffect, useRef, useState } from "react"
import { toast } from "sonner"
import { KeyRound, User } from "lucide-react"
import { useAuth } from "../../context/AuthContext"
import { useEmployees } from "../../context/EmployeesContext"
import { EmployeeFormModal } from "../employees/EmployeeFormModal"
import { ChangePasswordModal } from "./ChangePasswordModal"

export function AccountMenu({ showLabel, rowJustify }) {
  const { user } = useAuth()
  const { employees } = useEmployees()
  const [open, setOpen] = useState(false)
  const [editOpen, setEditOpen] = useState(false)
  const [passwordOpen, setPasswordOpen] = useState(false)
  const [menuPos, setMenuPos] = useState({ left: 0, bottom: 0 })
  const containerRef = useRef(null)
  const triggerRef = useRef(null)

  const myEmployee =
    employees.find((employee) => employee.id === user?.id) ??
    employees.find((employee) => employee.name === user?.name)

  useEffect(() => {
    function handleClickOutside(event) {
      if (containerRef.current && !containerRef.current.contains(event.target)) setOpen(false)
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

  function handleToggle() {
    if (!open && triggerRef.current) {
      const rect = triggerRef.current.getBoundingClientRect()
      setMenuPos({ left: rect.left, bottom: window.innerHeight - rect.top + 8 })
    }
    setOpen((v) => !v)
  }

  function handleEdit() {
    setOpen(false)
    if (!myEmployee) {
      toast.error("Não foi possível localizar seu cadastro.")
      return
    }
    setEditOpen(true)
  }

  function handlePassword() {
    setOpen(false)
    if (!myEmployee) {
      toast.error("Não foi possível localizar seu cadastro.")
      return
    }
    setPasswordOpen(true)
  }

  if (!user?.name) return null

  const initials = user.name
    .split(" ")
    .map((part) => part[0])
    .slice(0, 2)
    .join("")
    .toUpperCase()

  return (
    <div ref={containerRef}>
      <button
        ref={triggerRef}
        type="button"
        className={`flex w-full items-center justify-center gap-2.5 rounded-xl px-2.5 py-2 transition-colors duration-150 hover:bg-white/5 ${rowJustify}`}
        onClick={handleToggle}
      >
        <span className="flex h-[30px] w-[30px] flex-shrink-0 items-center justify-center rounded-full bg-sky-800 font-heading text-xs font-bold text-white">
          {initials}
        </span>
        <span
          className={`truncate text-[13px] font-semibold text-white ${showLabel ? "hidden md:inline" : "hidden"}`}
        >
          {user.name}
        </span>
      </button>

      {open && (
        <div
          className="animate-scale-in fixed z-[150] w-56 overflow-hidden rounded-2xl border border-[var(--color-border-light)] bg-[var(--color-surface)] shadow-[var(--shadow-pop)]"
          style={{ left: menuPos.left, bottom: menuPos.bottom }}
        >
          <div className="border-b border-[var(--color-border-light)] px-4 py-3">
            <p className="truncate text-sm font-bold text-[var(--color-text-h)]">{user.name}</p>
            <p className="truncate text-xs text-[var(--color-text-muted)]">{user.cpf}</p>
          </div>
          <button
            type="button"
            className="flex w-full items-center gap-2.5 px-4 py-2.5 text-left text-sm font-medium text-[var(--color-text)] transition-colors hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)]"
            onClick={handleEdit}
          >
            <User size={16} />
            Editar meus dados
          </button>
          <button
            type="button"
            className="flex w-full items-center gap-2.5 px-4 py-2.5 text-left text-sm font-medium text-[var(--color-text)] transition-colors hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)]"
            onClick={handlePassword}
          >
            <KeyRound size={16} />
            Redefinir senha
          </button>
        </div>
      )}

      <EmployeeFormModal open={editOpen} onClose={() => setEditOpen(false)} employee={myEmployee} />
      <ChangePasswordModal open={passwordOpen} onClose={() => setPasswordOpen(false)} employee={myEmployee} />
    </div>
  )
}
