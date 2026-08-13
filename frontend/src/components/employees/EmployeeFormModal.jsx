import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { RadioGroup } from "../ui/RadioGroup"
import { useEmployees } from "../../context/EmployeesContext"
import { useSectors } from "../../context/SectorsContext"
import { useAuth } from "../../context/AuthContext"
import { useHistory } from "../../context/HistoryContext"
import { maskCPF, maskPhone, onlyDigits } from "../../lib/masks"
import { EMPLOYMENT_TYPE_OPTIONS } from "../../lib/employmentTypes"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT } from "../../styles/uiClasses"

const initialState = {
  name: "",
  cpf: "",
  role: "",
  department: "",
  phone: "",
  email: "",
  employmentType: "funcionario",
}

export function EmployeeFormModal({ open, onClose, employee }) {
  const { addEmployee, updateEmployee } = useEmployees()
  const { sectors } = useSectors()
  const { user } = useAuth()
  const { logEvent } = useHistory()
  const [form, setForm] = useState(initialState)
  const [loading, setLoading] = useState(false)

  const isEdit = Boolean(employee)

  useEffect(() => {
    if (!open) return
    setForm(
      employee
        ? {
            name: employee.name,
            cpf: employee.cpf,
            role: employee.role,
            department: employee.department,
            phone: employee.phone,
            email: employee.email,
            employmentType: employee.employmentType ?? "funcionario",
          }
        : initialState
    )
  }, [open, employee])

  function handleClose() {
    setForm(initialState)
    onClose()
  }

  function update(field) {
    return (event) => setForm((f) => ({ ...f, [field]: event.target.value }))
  }

  async function handleSubmit(event) {
    event.preventDefault()

    if (!form.name.trim() || onlyDigits(form.cpf).length !== 11 || !form.role.trim() || !form.department.trim()) {
      toast.error("Preencha nome, CPF, cargo e departamento.")
      return
    }

    setLoading(true)
    await new Promise((resolve) => setTimeout(resolve, 600))

    if (isEdit) {
      updateEmployee(employee.id, { ...form })
      logEvent({
        type: "employee_updated",
        title: "Funcionário atualizado",
        description: `Dados de ${form.name} foram atualizados.`,
        actor: user?.name ?? "Sistema",
      })
      toast.success(`${form.name} atualizado(a) com sucesso.`)
    } else {
      addEmployee({ ...form })
      logEvent({
        type: "employee_added",
        title: "Novo funcionário cadastrado",
        description: `${form.name} foi adicionado(a) ao quadro de ${form.department}.`,
        actor: user?.name ?? "Sistema",
      })
      toast.success(`${form.name} cadastrado(a) com sucesso.`)
    }

    setLoading(false)
    handleClose()
  }

  return (
    <Modal open={open} onClose={handleClose} title={isEdit ? "Atualizar funcionário" : "Novo funcionário"} size="lg">
      <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
        <label className={FIELD_LABEL}>
          <span>Nome completo</span>
          <div className={FIELD_WRAP}>
            <input
              type="text"
              placeholder="Nome do funcionário"
              value={form.name}
              onChange={update("name")}
              className={FIELD_INPUT}
            />
          </div>
        </label>

        <div className="flex gap-3 max-sm:flex-col">
          <label className={`flex-1 ${FIELD_LABEL}`}>
            <span>CPF</span>
            <div className={FIELD_WRAP}>
              <input
                type="text"
                inputMode="numeric"
                placeholder="000.000.000-00"
                value={form.cpf}
                onChange={(event) => setForm((f) => ({ ...f, cpf: maskCPF(event.target.value) }))}
                className={FIELD_INPUT}
              />
            </div>
          </label>

          <label className={`flex-1 ${FIELD_LABEL}`}>
            <span>Telefone</span>
            <div className={FIELD_WRAP}>
              <input
                type="tel"
                inputMode="numeric"
                placeholder="(00) 00000-0000"
                value={form.phone}
                onChange={(event) => setForm((f) => ({ ...f, phone: maskPhone(event.target.value) }))}
                className={FIELD_INPUT}
              />
            </div>
          </label>
        </div>

        <div className="flex gap-3 max-sm:flex-col">
          <label className={`flex-1 ${FIELD_LABEL}`}>
            <span>Cargo</span>
            <div className={FIELD_WRAP}>
              <input
                type="text"
                placeholder="Ex: Analista de RH"
                value={form.role}
                onChange={update("role")}
                className={FIELD_INPUT}
              />
            </div>
          </label>

          <label className={`flex-1 ${FIELD_LABEL}`}>
            <span>Departamento</span>
            <div className={FIELD_WRAP}>
              <input
                type="text"
                list="department-sectors"
                placeholder="Ex: SEDCA/UIP"
                value={form.department}
                onChange={update("department")}
                className={FIELD_INPUT}
              />
              <datalist id="department-sectors">
                {sectors.map((sector) => (
                  <option key={sector} value={sector} />
                ))}
              </datalist>
            </div>
          </label>
        </div>

        <label className={FIELD_LABEL}>
          <span>Tipo de vínculo</span>
          <RadioGroup
            name="employmentType"
            options={EMPLOYMENT_TYPE_OPTIONS}
            value={form.employmentType}
            onChange={(value) => setForm((f) => ({ ...f, employmentType: value }))}
          />
        </label>

        <label className={FIELD_LABEL}>
          <span>E-mail</span>
          <div className={FIELD_WRAP}>
            <input
              type="email"
              placeholder="nome@sejusc.rj.gov.br"
              value={form.email}
              onChange={update("email")}
              className={FIELD_INPUT}
            />
          </div>
        </label>

        <div className="mt-1 flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={handleClose} disabled={loading}>
            Cancelar
          </Button>
          <Button type="submit" variant="primary" disabled={loading}>
            {loading ? "Salvando..." : isEdit ? "Salvar alterações" : "Cadastrar"}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
