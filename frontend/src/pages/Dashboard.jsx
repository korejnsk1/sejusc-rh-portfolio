import { useState } from "react"
import { toast } from "sonner"
import { CalendarClock, CheckCircle2, ClipboardList, Loader2, Plus, UserCheck, Users, XCircle } from "lucide-react"
import { Card } from "../components/ui/Card"
import { StatCard } from "../components/ui/StatCard"
import { Button } from "../components/ui/Button"
import { EmployeeFormModal } from "../components/employees/EmployeeFormModal"
import { useEmployees } from "../context/EmployeesContext"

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
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="mb-1 font-heading text-xl font-bold text-[var(--color-text-h)]">Visão geral</h2>
          <p className="text-[13px] text-[var(--color-text)]">
            Resumo das atividades do setor de Recursos Humanos.
          </p>
        </div>
        <Button variant="primary" icon={Plus} onClick={() => setEmployeeModalOpen(true)}>
          Novo Funcionário
        </Button>
      </div>

      <div className="grid grid-cols-[repeat(auto-fit,minmax(200px,1fr))] gap-4">
        <StatCard icon={Users} label="Funcionários ativos" value={employees.length} variant="info" />
        <StatCard icon={UserCheck} label="Presenças hoje" value="112" variant="secondary" />
        <StatCard icon={ClipboardList} label="Solicitações pendentes" value="7" variant="warning" />
        <StatCard icon={CalendarClock} label="Eventos este mês" value="4" variant="error" />
      </div>

      <Card title="Painel Power BI" description="Relatório interativo com indicadores do setor.">
        <div className="relative aspect-video overflow-hidden rounded-xl bg-[var(--color-surface-alt)]">
          <iframe
            title="Painel Power BI"
            src="https://app.powerbi.com/view?r=eyJrIjoiMWFlZWRmYzItOGRiOC00ZjU0LWIzOTgtMzMzYjc5OTk1NDc0IiwidCI6Ijg1NDczOTk4LTFmODEtNDAxMS1iYzk3LTg3YWUwNGU2MTIwNCJ9"
            allowFullScreen
            className="absolute inset-0 h-full w-full border-0"
          />
        </div>
      </Card>

      <Card
        title="Estrutura do frontend"
        description="React + Vite, ícones Lucide, roteamento (react-router-dom) e notificações (Sonner)."
      >
        <div className="flex flex-wrap gap-3">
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
