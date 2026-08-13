import { Modal } from "../ui/Modal"
import { EMPLOYMENT_TYPE_LABELS } from "../../lib/employmentTypes"

function Row({ label, value }) {
  return (
    <div className="flex items-baseline justify-between gap-4 border-b border-[var(--color-border-light)] pb-3 text-[13px] last:border-b-0 last:pb-0">
      <span className="flex-shrink-0 text-[var(--color-text-muted)]">{label}</span>
      <strong className="text-right font-semibold text-[var(--color-text-h)]">{value}</strong>
    </div>
  )
}

export function EmployeeRecordModal({ employee, onClose }) {
  return (
    <Modal open={Boolean(employee)} onClose={onClose} title="Ficha do Funcionário">
      {employee && (
        <div className="flex flex-col gap-3">
          <Row label="Nome completo" value={employee.name} />
          <Row label="CPF" value={employee.cpf} />
          <Row label="Cargo" value={employee.role} />
          <Row label="Setor" value={employee.department} />
          <Row
            label="Tipo de vínculo"
            value={EMPLOYMENT_TYPE_LABELS[employee.employmentType] ?? EMPLOYMENT_TYPE_LABELS.funcionario}
          />
          <Row label="Telefone" value={employee.phone} />
          <Row label="E-mail" value={employee.email} />
          <Row label="Status" value={employee.active === false ? "Inativo" : "Ativo"} />
        </div>
      )}
    </Modal>
  )
}
