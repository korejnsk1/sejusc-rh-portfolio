import { useEffect, useMemo, useState } from "react"
import { useNavigate } from "react-router-dom"
import { Search, User } from "lucide-react"
import { useEmployees } from "../../context/EmployeesContext"

export function CommandPalette({ open, onClose }) {
  const { employees } = useEmployees()
  const navigate = useNavigate()
  const [query, setQuery] = useState("")
  const [activeIndex, setActiveIndex] = useState(0)

  const results = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return employees.slice(0, 8)
    return employees
      .filter(
        (employee) =>
          employee.name.toLowerCase().includes(q) ||
          employee.cpf.includes(q) ||
          employee.role.toLowerCase().includes(q) ||
          employee.department.toLowerCase().includes(q)
      )
      .slice(0, 8)
  }, [employees, query])

  useEffect(() => {
    if (open) setQuery("")
  }, [open])

  useEffect(() => {
    setActiveIndex(0)
  }, [query])

  function handleSelect(employee) {
    if (!employee) return
    onClose()
    navigate("/funcionarios")
  }

  function handleKeyDown(event) {
    if (event.key === "Escape") {
      onClose()
    } else if (event.key === "ArrowDown") {
      event.preventDefault()
      setActiveIndex((i) => Math.min(i + 1, results.length - 1))
    } else if (event.key === "ArrowUp") {
      event.preventDefault()
      setActiveIndex((i) => Math.max(i - 1, 0))
    } else if (event.key === "Enter") {
      event.preventDefault()
      handleSelect(results[activeIndex])
    }
  }

  if (!open) return null

  return (
    <div
      className="animate-fade-in fixed inset-0 z-[200] flex items-start justify-center bg-slate-950/60 px-6 pt-[12vh] pb-6 backdrop-blur-[2px]"
      onClick={onClose}
    >
      <div
        className="animate-scale-in w-full max-w-[560px] overflow-hidden rounded-3xl border border-[var(--color-border-light)] bg-[var(--color-surface)] shadow-[var(--shadow-pop)]"
        onClick={(event) => event.stopPropagation()}
        onKeyDown={handleKeyDown}
      >
        <div className="flex items-center gap-2.5 border-b border-[var(--color-border-light)] px-4.5 py-4 text-[var(--color-text-muted)]">
          <Search size={18} />
          <input
            autoFocus
            type="text"
            placeholder="Buscar funcionário por nome, CPF ou cargo..."
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            className="flex-1 border-0 bg-transparent text-[15px] text-[var(--color-text-h)] outline-none"
          />
          <kbd className="rounded border border-[var(--color-border)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--color-text-muted)]">
            Esc
          </kbd>
        </div>

        <div className="flex max-h-90 flex-col gap-0.5 overflow-y-auto p-2">
          {results.length === 0 ? (
            <p className="m-0 px-4 py-8 text-center text-[13px] text-[var(--color-text-muted)]">
              Nenhum funcionário encontrado.
            </p>
          ) : (
            results.map((employee, index) => (
              <button
                type="button"
                key={employee.id}
                className={`flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left transition-colors hover:bg-sky-800/10 dark:hover:bg-sky-400/10 ${
                  index === activeIndex ? "bg-sky-800/10 dark:bg-sky-400/10" : ""
                }`}
                onMouseEnter={() => setActiveIndex(index)}
                onClick={() => handleSelect(employee)}
              >
                <span className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-full bg-[var(--color-surface-alt)] text-sky-800 dark:text-sky-400">
                  <User size={16} />
                </span>
                <span className="flex min-w-0 flex-1 flex-col leading-tight">
                  <span className="text-sm font-semibold text-[var(--color-text-h)]">{employee.name}</span>
                  <span className="truncate text-xs text-[var(--color-text-muted)]">
                    {employee.role} · {employee.department}
                  </span>
                </span>
                <span className="flex-shrink-0 text-xs text-[var(--color-text-muted)]">{employee.cpf}</span>
              </button>
            ))
          )}
        </div>
      </div>
    </div>
  )
}
