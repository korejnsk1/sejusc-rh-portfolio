import { useEffect, useMemo, useState } from "react"
import { useNavigate } from "react-router-dom"
import { Search, User } from "lucide-react"
import { useEmployees } from "../../context/EmployeesContext"
import "./command-palette.css"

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
    <div className="command-overlay" onClick={onClose}>
      <div className="command-palette" onClick={(event) => event.stopPropagation()} onKeyDown={handleKeyDown}>
        <div className="command-search">
          <Search size={18} />
          <input
            autoFocus
            type="text"
            placeholder="Buscar funcionário por nome, CPF ou cargo..."
            value={query}
            onChange={(event) => setQuery(event.target.value)}
          />
          <kbd>Esc</kbd>
        </div>

        <div className="command-results">
          {results.length === 0 ? (
            <p className="command-empty">Nenhum funcionário encontrado.</p>
          ) : (
            results.map((employee, index) => (
              <button
                type="button"
                key={employee.id}
                className={`command-result${index === activeIndex ? " active" : ""}`}
                onMouseEnter={() => setActiveIndex(index)}
                onClick={() => handleSelect(employee)}
              >
                <span className="command-result-avatar">
                  <User size={16} />
                </span>
                <span className="command-result-text">
                  <span className="command-result-name">{employee.name}</span>
                  <span className="command-result-meta">
                    {employee.role} · {employee.department}
                  </span>
                </span>
                <span className="command-result-cpf">{employee.cpf}</span>
              </button>
            ))
          )}
        </div>
      </div>
    </div>
  )
}
