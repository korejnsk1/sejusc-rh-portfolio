import { useState } from "react"
import { toast } from "sonner"
import { Pencil, Plus, UserCheck, UserX } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Button } from "../../components/ui/Button"
import { EmployeeFormModal } from "../../components/employees/EmployeeFormModal"
import { AddUserModal } from "../../components/admin/AddUserModal"
import { useEmployees } from "../../context/EmployeesContext"
import { useHistory } from "../../context/HistoryContext"
import { useAuth } from "../../context/AuthContext"
import { STATUS_BADGE, STATUS_BADGE_SUCCESS, STATUS_BADGE_WARNING, AVATAR_CHIP } from "../../styles/uiClasses"

export function UsersManagement() {
  const { employees, toggleEmployeeActive } = useEmployees()
  const { logEvent } = useHistory()
  const { user } = useAuth()
  const isAdmin = user?.role === "admin"

  const [addModalOpen, setAddModalOpen] = useState(false)
  const [editingEmployee, setEditingEmployee] = useState(null)

  function handleToggleActive(employee) {
    const wasActive = employee.active !== false
    toggleEmployeeActive(employee.id)
    logEvent({
      type: wasActive ? "employee_removed" : "employee_updated",
      title: wasActive ? "Usuário desativado" : "Usuário reativado",
      description: `${employee.name} teve o acesso ${wasActive ? "desativado" : "reativado"}.`,
      actor: user?.name ?? "Sistema",
    })
    toast.success(`${employee.name} ${wasActive ? "desativado(a)" : "reativado(a)"} com sucesso.`)
  }

  return (
    <>
      <Card
        title="Gerenciamento de Usuários"
        description="Contas com acesso ao sistema SEJUSC-RH."
        actions={
          isAdmin ? (
            <Button variant="primary" icon={Plus} onClick={() => setAddModalOpen(true)}>
              Novo Usuário
            </Button>
          ) : null
        }
      >
        <div className="flex flex-col gap-1">
          {employees.map((employee) => {
            const isActive = employee.active !== false

            return (
              <div
                key={employee.id}
                className={`flex items-center gap-3 rounded-xl px-2 py-2.5 transition-colors hover:bg-[var(--color-surface-alt)] max-sm:flex-wrap ${
                  isActive ? "" : "opacity-60"
                }`}
              >
                <span className={`h-9 w-9 text-[13px] ${AVATAR_CHIP}`}>
                  {employee.name
                    .split(" ")
                    .map((part) => part[0])
                    .slice(0, 2)
                    .join("")
                    .toUpperCase()}
                </span>
                <div className="flex min-w-0 flex-1 flex-col leading-tight">
                  <span className="text-sm font-semibold text-[var(--color-text-h)]">{employee.name}</span>
                  <span className="truncate text-xs text-[var(--color-text-muted)]">
                    {employee.role || "Sem cargo definido"}
                    {employee.department ? ` · ${employee.department}` : ""}
                  </span>
                </div>
                <span className={`${STATUS_BADGE} ${isActive ? STATUS_BADGE_SUCCESS : STATUS_BADGE_WARNING}`}>
                  {isActive ? "Ativo" : "Inativo"}
                </span>
                <div className="flex flex-shrink-0 gap-1 max-sm:w-full max-sm:justify-end">
                  <Button
                    variant="ghost"
                    icon={Pencil}
                    onClick={() => setEditingEmployee(employee)}
                    aria-label={`Editar ${employee.name}`}
                  >
                    Editar
                  </Button>
                  <Button
                    variant="ghost"
                    icon={isActive ? UserX : UserCheck}
                    onClick={() => handleToggleActive(employee)}
                    aria-label={`${isActive ? "Desativar" : "Reativar"} ${employee.name}`}
                  >
                    {isActive ? "Desativar" : "Reativar"}
                  </Button>
                </div>
              </div>
            )
          })}
        </div>
      </Card>

      <AddUserModal open={addModalOpen} onClose={() => setAddModalOpen(false)} />
      <EmployeeFormModal
        open={Boolean(editingEmployee)}
        onClose={() => setEditingEmployee(null)}
        employee={editingEmployee}
      />
    </>
  )
}
