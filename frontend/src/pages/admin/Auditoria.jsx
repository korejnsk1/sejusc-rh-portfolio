import { Card } from "../../components/ui/Card"
import { useHistory } from "../../context/HistoryContext"

const TYPE_LABELS = {
  employee_added: "Funcionário adicionado",
  employee_updated: "Funcionário atualizado",
  employee_removed: "Funcionário desligado",
  login: "Login",
  logout: "Logout",
  access_recovery: "Recuperação de acesso",
  password_reset: "Senha redefinida",
  frequency: "Frequência",
  holiday: "Feriado",
  sector_added: "Setor cadastrado",
}

export function Auditoria() {
  const { events } = useHistory()

  return (
    <Card title="Auditoria" description="Registro técnico de todas as ações realizadas no sistema.">
      <div className="overflow-x-auto rounded-2xl border border-[var(--color-border-light)]">
        <table className="w-full border-collapse text-[13px]">
          <thead>
            <tr>
              {["Data/Hora", "Tipo", "Usuário", "Detalhes"].map((heading) => (
                <th
                  key={heading}
                  className="border-b-2 border-[var(--color-border)] bg-[var(--color-surface-alt)] px-3 py-2.5 text-left text-xs font-semibold tracking-wide text-[var(--color-text-muted)] uppercase whitespace-nowrap"
                >
                  {heading}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="[&>tr:last-child>td]:border-b-0">
            {events.map((event) => (
              <tr key={event.id}>
                <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top text-[var(--color-text)]">
                  {new Date(event.timestamp).toLocaleString("pt-BR")}
                </td>
                <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top font-semibold whitespace-nowrap text-[var(--color-text-h)]">
                  {TYPE_LABELS[event.type] ?? event.type}
                </td>
                <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top text-[var(--color-text)]">
                  {event.actor}
                </td>
                <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top text-[var(--color-text)]">
                  {event.description}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  )
}
