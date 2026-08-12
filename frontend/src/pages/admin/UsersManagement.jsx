import { Card } from "../../components/ui/Card"
import { useEmployees } from "../../context/EmployeesContext"
import { STATUS_BADGE, STATUS_BADGE_SUCCESS, STATUS_BADGE_WARNING } from "../../styles/uiClasses"

export function UsersManagement() {
  const { employees } = useEmployees()

  return (
    <Card title="Gerenciamento de Usuários" description="Contas com acesso ao sistema SEJUSC-RH.">
      <div className="flex flex-col gap-1">
        {employees.map((employee) => {
          const isActive = employee.active !== false

          return (
            <div
              key={employee.id}
              className="flex items-center gap-3 rounded-lg px-2 py-2.5 hover:bg-[var(--color-surface-alt)]"
            >
              <span className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full bg-sky-800/10 font-heading text-[13px] font-bold text-sky-800">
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
                  {employee.role} · {employee.department}
                </span>
              </div>
              <span className={`${STATUS_BADGE} ${isActive ? STATUS_BADGE_SUCCESS : STATUS_BADGE_WARNING}`}>
                {isActive ? "Ativo" : "Inativo"}
              </span>
            </div>
          )
        })}
      </div>
    </Card>
  )
}
