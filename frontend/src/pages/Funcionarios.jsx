import { useState } from "react"
import { Plus } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { EmployeeFormModal } from "../components/employees/EmployeeFormModal"
import { useEmployees } from "../context/EmployeesContext"
import "./funcionarios.css"

export function Funcionarios() {
  const { employees } = useEmployees()
  const [modalOpen, setModalOpen] = useState(false)

  return (
    <>
      <Card
        title="Funcionários"
        description="Cadastro e listagem dos servidores da secretaria."
        actions={
          <Button variant="primary" icon={Plus} onClick={() => setModalOpen(true)}>
            Novo Funcionário
          </Button>
        }
      >
        <div className="employee-list">
          {employees.map((employee) => (
            <div key={employee.id} className="employee-row">
              <span className="employee-avatar">
                {employee.name
                  .split(" ")
                  .map((part) => part[0])
                  .slice(0, 2)
                  .join("")
                  .toUpperCase()}
              </span>
              <div className="employee-info">
                <span className="employee-name">{employee.name}</span>
                <span className="employee-meta">
                  {employee.role} · {employee.department}
                </span>
              </div>
              <span className="employee-cpf">{employee.cpf}</span>
            </div>
          ))}
        </div>
      </Card>

      <EmployeeFormModal open={modalOpen} onClose={() => setModalOpen(false)} />
    </>
  )
}
