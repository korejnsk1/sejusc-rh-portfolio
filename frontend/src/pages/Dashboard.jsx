import { useState } from "react"
import { toast } from "sonner"
import { CalendarClock, CheckCircle2, ClipboardList, Loader2, Plus, UserCheck, Users, XCircle } from "lucide-react"
import { Card } from "../components/ui/Card"
import { StatCard } from "../components/ui/StatCard"
import { Button } from "../components/ui/Button"
import { EmployeeFormModal } from "../components/employees/EmployeeFormModal"
import { useEmployees } from "../context/EmployeesContext"
import "./dashboard.css"

export function Dashboard() {
  const { employees } = useEmployees()
  const [employeeModalOpen, setEmployeeModalOpen] = useState(false)

  function handlePromiseToast() {
    const fakeRequest = new Promise((resolve, reject) => {
      setTimeout(() => (Math.random() > 0.3 ? resolve() : reject()), 1500)
    })

    toast.promise(fakeRequest, {
      loading: "Salvando...",
      success: "Registro salvo com sucesso.",
      error: "Falha ao salvar o registro.",
    })
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <div>
          <h2 className="dashboard-title">Visão geral</h2>
          <p className="dashboard-subtitle">Resumo das atividades do setor de Recursos Humanos.</p>
        </div>
        <Button variant="primary" icon={Plus} onClick={() => setEmployeeModalOpen(true)}>
          Novo Funcionário
        </Button>
      </div>

      <div className="stat-grid">
        <StatCard icon={Users} label="Funcionários ativos" value={employees.length} variant="info" />
        <StatCard icon={UserCheck} label="Presenças hoje" value="112" variant="secondary" />
        <StatCard icon={ClipboardList} label="Solicitações pendentes" value="7" variant="warning" />
        <StatCard icon={CalendarClock} label="Eventos este mês" value="4" variant="error" />
      </div>

      <Card
        title="Estrutura do frontend"
        description="React + Vite, ícones Lucide, roteamento (react-router-dom) e notificações (Sonner)."
      >
        <div className="dashboard-actions">
          <Button
            variant="secondary"
            icon={CheckCircle2}
            onClick={() => toast.success("Operação concluída com sucesso.")}
          >
            Toast de sucesso
          </Button>

          <Button variant="danger" icon={XCircle} onClick={() => toast.error("Algo deu errado.")}>
            Toast de erro
          </Button>

          <Button variant="secondary" icon={Loader2} onClick={handlePromiseToast}>
            Toast de promise
          </Button>
        </div>
      </Card>

      <EmployeeFormModal open={employeeModalOpen} onClose={() => setEmployeeModalOpen(false)} />
    </div>
  )
}
