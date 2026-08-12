import { useState } from "react"
import { toast } from "sonner"
import { FileText, Paperclip, Plus, RefreshCw, UserCheck, UserX } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { EmployeeFormModal } from "../components/employees/EmployeeFormModal"
import { EmployeeRecordModal } from "../components/employees/EmployeeRecordModal"
import { useEmployees } from "../context/EmployeesContext"
import { useHistory } from "../context/HistoryContext"
import { useAuth } from "../context/AuthContext"
import { STATUS_BADGE, STATUS_BADGE_WARNING } from "../styles/uiClasses"

const CARD_ACTION_BUTTON = "justify-center px-2 py-[7px] text-[12.5px]"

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
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {employees.map((employee) => {
            const isActive = employee.active !== false

            return (
              <div
                key={employee.id}
                className={`flex flex-col gap-3.5 rounded-xl border border-[var(--color-border-light)] bg-[var(--color-surface-alt)] p-4 ${
                  isActive ? "" : "opacity-60"
                }`}
              >
                <div className="flex items-center gap-2.5">
                  <span className="flex h-[38px] w-[38px] flex-shrink-0 items-center justify-center rounded-full bg-sky-800/10 font-heading text-[13px] font-bold text-sky-800">
                    {initials(employee.name)}
                  </span>
                  <div className="flex min-w-0 flex-1 flex-col leading-tight">
                    <span className="truncate text-sm font-bold text-[var(--color-text-h)]">{employee.name}</span>
                    <span className="truncate text-xs text-[var(--color-text-muted)]">{employee.department}</span>
                  </div>
                  {!isActive && (
                    <span className={`${STATUS_BADGE} ${STATUS_BADGE_WARNING}`}>Inativo</span>
                  )}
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
      </Card>

      <EmployeeFormModal open={modalOpen} onClose={() => setModalOpen(false)} employee={editingEmployee} />
      <EmployeeRecordModal employee={recordEmployee} onClose={() => setRecordEmployee(null)} />
    </>
  )
}
