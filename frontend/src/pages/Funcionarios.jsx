import { useMemo, useState } from "react"
import { toast } from "sonner"
import { Building2, FileText, Paperclip, Plus, RefreshCw, Search, UserCheck, UserX, X } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { RadioGroup } from "../components/ui/RadioGroup"
import { EmployeeFormModal } from "../components/employees/EmployeeFormModal"
import { EmployeeRecordModal } from "../components/employees/EmployeeRecordModal"
import { useEmployees } from "../context/EmployeesContext"
import { useHistory } from "../context/HistoryContext"
import { useAuth } from "../context/AuthContext"
import { EMPLOYMENT_TYPE_OPTIONS } from "../lib/employmentTypes"
import {
  STATUS_BADGE,
  STATUS_BADGE_WARNING,
  FIELD_WRAP,
  FIELD_INPUT,
  PLACEHOLDER_TEXT,
  AVATAR_CHIP,
} from "../styles/uiClasses"

const CARD_ACTION_BUTTON = "justify-center px-2 py-[7px] text-[12.5px]"

const STATUS_OPTIONS = [
  { value: "all", label: "Todos" },
  { value: "active", label: "Ativo" },
  { value: "inactive", label: "Inativo" },
]

const TYPE_OPTIONS = [{ value: "all", label: "Todos" }, ...EMPLOYMENT_TYPE_OPTIONS]

const DEFAULT_FILTERS = { search: "", sector: "all", status: "all", type: "all" }

function initials(name) {
  return name
    .split(" ")
    .map((part) => part[0])
    .slice(0, 2)
    .join("")
    .toUpperCase()
}

export function Funcionarios() {
  const { employees, toggleEmployeeActive } = useEmployees()
  const { logEvent } = useHistory()
  const { user } = useAuth()

  const [modalOpen, setModalOpen] = useState(false)
  const [editingEmployee, setEditingEmployee] = useState(null)
  const [recordEmployee, setRecordEmployee] = useState(null)
  const [filters, setFilters] = useState(DEFAULT_FILTERS)

  const sectors = useMemo(
    () => Array.from(new Set(employees.map((employee) => employee.department))).sort((a, b) => a.localeCompare(b)),
    [employees]
  )

  const filteredEmployees = useMemo(() => {
    const term = filters.search.trim().toLowerCase()

    return employees.filter((employee) => {
      const isActive = employee.active !== false
      const employmentType = employee.employmentType ?? "funcionario"

      if (term && !employee.name.toLowerCase().includes(term)) return false
      if (filters.sector !== "all" && employee.department !== filters.sector) return false
      if (filters.status === "active" && !isActive) return false
      if (filters.status === "inactive" && isActive) return false
      if (filters.type !== "all" && employmentType !== filters.type) return false

      return true
    })
  }, [employees, filters])

  const hasActiveFilters =
    filters.search.trim() !== "" || filters.sector !== "all" || filters.status !== "all" || filters.type !== "all"

  function handleOpenCreate() {
    setEditingEmployee(null)
    setModalOpen(true)
  }

  function handleOpenEdit(employee) {
    setEditingEmployee(employee)
    setModalOpen(true)
  }

  function handleToggleActive(employee) {
    const wasActive = employee.active !== false
    toggleEmployeeActive(employee.id)
    logEvent({
      type: wasActive ? "employee_removed" : "employee_updated",
      title: wasActive ? "Funcionário inativado" : "Funcionário reativado",
      description: `${employee.name} foi ${wasActive ? "inativado(a)" : "reativado(a)"}.`,
      actor: user?.name ?? "Sistema",
    })
    toast.success(`${employee.name} ${wasActive ? "inativado(a)" : "reativado(a)"} com sucesso.`)
  }

  return (
    <>
      <Card
        title="Funcionários"
        description="Cadastro e listagem dos servidores da secretaria."
        actions={
          <Button variant="primary" icon={Plus} onClick={handleOpenCreate}>
            Novo Funcionário
          </Button>
        }
      >
        <div className="mb-5 flex flex-col gap-4 rounded-2xl border border-[var(--color-border-light)] bg-[var(--color-surface-alt)] p-4">
          <div className="flex flex-wrap gap-3">
            <div className={`min-w-[220px] flex-1 ${FIELD_WRAP}`}>
              <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
              <input
                type="text"
                placeholder="Buscar por nome..."
                value={filters.search}
                onChange={(event) => setFilters((f) => ({ ...f, search: event.target.value }))}
                className={FIELD_INPUT}
              />
            </div>

            <div className={`w-full sm:w-64 ${FIELD_WRAP}`}>
              <Building2 size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
              <select
                value={filters.sector}
                onChange={(event) => setFilters((f) => ({ ...f, sector: event.target.value }))}
                className={FIELD_INPUT}
              >
                <option value="all">Todos os setores</option>
                {sectors.map((sector) => (
                  <option key={sector} value={sector}>
                    {sector}
                  </option>
                ))}
              </select>
            </div>

            {hasActiveFilters && (
              <Button
                type="button"
                variant="ghost"
                icon={X}
                onClick={() => setFilters(DEFAULT_FILTERS)}
                className="flex-shrink-0"
              >
                Limpar filtros
              </Button>
            )}
          </div>

          <div className="flex flex-wrap items-center gap-x-6 gap-y-3">
            <div className="flex items-center gap-2.5">
              <span className="text-xs font-semibold text-[var(--color-text-muted)]">Status</span>
              <RadioGroup
                name="status-filter"
                options={STATUS_OPTIONS}
                value={filters.status}
                onChange={(value) => setFilters((f) => ({ ...f, status: value }))}
              />
            </div>

            <div className="flex items-center gap-2.5">
              <span className="text-xs font-semibold text-[var(--color-text-muted)]">Vínculo</span>
              <RadioGroup
                name="type-filter"
                options={TYPE_OPTIONS}
                value={filters.type}
                onChange={(value) => setFilters((f) => ({ ...f, type: value }))}
              />
            </div>
          </div>
        </div>

        {filteredEmployees.length === 0 ? (
          <p className={PLACEHOLDER_TEXT}>Nenhum funcionário encontrado com os filtros selecionados.</p>
        ) : (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
            {filteredEmployees.map((employee) => {
              const isActive = employee.active !== false

              return (
                <div
                  key={employee.id}
                  className={`flex flex-col gap-3.5 rounded-2xl border border-[var(--color-border-light)] bg-[var(--color-surface-alt)] p-4 transition-all duration-200 hover:-translate-y-0.5 hover:shadow-[var(--shadow-card)] ${
                    isActive ? "" : "opacity-60"
                  }`}
                >
                  <div className="flex items-center gap-2.5">
                    <span className={`h-[38px] w-[38px] text-[13px] ${AVATAR_CHIP}`}>{initials(employee.name)}</span>
                    <div className="flex min-w-0 flex-1 flex-col leading-tight">
                      <span className="truncate text-sm font-bold text-[var(--color-text-h)]">{employee.name}</span>
                      <span className="truncate text-xs text-[var(--color-text-muted)]">{employee.department}</span>
                    </div>
                    {!isActive && <span className={`${STATUS_BADGE} ${STATUS_BADGE_WARNING}`}>Inativo</span>}
                  </div>

                  <div className="grid grid-cols-2 gap-2">
                    <Button
                      variant="secondary"
                      icon={RefreshCw}
                      className={CARD_ACTION_BUTTON}
                      onClick={() => handleOpenEdit(employee)}
                    >
                      Atualizar
                    </Button>
                    <Button
                      variant="secondary"
                      icon={Paperclip}
                      className={CARD_ACTION_BUTTON}
                      onClick={() => toast("Nenhum anexo disponível ainda.")}
                    >
                      Anexos
                    </Button>
                    <Button
                      variant="secondary"
                      icon={FileText}
                      className={CARD_ACTION_BUTTON}
                      onClick={() => setRecordEmployee(employee)}
                    >
                      Ficha
                    </Button>
                    <Button
                      variant={isActive ? "danger" : "secondary"}
                      icon={isActive ? UserX : UserCheck}
                      className={CARD_ACTION_BUTTON}
                      onClick={() => handleToggleActive(employee)}
                    >
                      {isActive ? "Inativar" : "Reativar"}
                    </Button>
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </Card>

      <EmployeeFormModal open={modalOpen} onClose={() => setModalOpen(false)} employee={editingEmployee} />
      <EmployeeRecordModal employee={recordEmployee} onClose={() => setRecordEmployee(null)} />
    </>
  )
}
