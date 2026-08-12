import { useState } from "react"
import { toast } from "sonner"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { useEmployees } from "../../context/EmployeesContext"
import { maskCPF, maskPhone, onlyDigits } from "../../lib/masks"
import "../../styles/form.css"
import "./employee-form-modal.css"

const initialState = { name: "", cpf: "", role: "", department: "", phone: "", email: "" }

export function EmployeeFormModal({ open, onClose }) {
  const { addEmployee } = useEmployees()
  const [form, setForm] = useState(initialState)
  const [loading, setLoading] = useState(false)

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
    addEmployee({ ...form })
    setLoading(false)
    toast.success(`${form.name} cadastrado(a) com sucesso.`)
    handleClose()
  }

  return (
    <Modal open={open} onClose={handleClose} title="Novo funcionário" size="lg">
      <form className="employee-form" onSubmit={handleSubmit}>
        <label className="field">
          <span>Nome completo</span>
          <div className="field-input">
            <input type="text" placeholder="Nome do funcionário" value={form.name} onChange={update("name")} />
          </div>
        </label>

        <div className="employee-form-row">
          <label className="field">
            <span>CPF</span>
            <div className="field-input">
              <input
                type="text"
                inputMode="numeric"
                placeholder="000.000.000-00"
                value={form.cpf}
                onChange={(event) => setForm((f) => ({ ...f, cpf: maskCPF(event.target.value) }))}
              />
            </div>
          </label>

          <label className="field">
            <span>Telefone</span>
            <div className="field-input">
              <input
                type="tel"
                inputMode="numeric"
                placeholder="(00) 00000-0000"
                value={form.phone}
                onChange={(event) => setForm((f) => ({ ...f, phone: maskPhone(event.target.value) }))}
              />
            </div>
          </label>
        </div>

        <div className="employee-form-row">
          <label className="field">
            <span>Cargo</span>
            <div className="field-input">
              <input
                type="text"
                placeholder="Ex: Analista de RH"
                value={form.role}
                onChange={update("role")}
              />
            </div>
          </label>

          <label className="field">
            <span>Departamento</span>
            <div className="field-input">
              <input
                type="text"
                placeholder="Ex: Recursos Humanos"
                value={form.department}
                onChange={update("department")}
              />
            </div>
          </label>
        </div>

        <label className="field">
          <span>E-mail</span>
          <div className="field-input">
            <input
              type="email"
              placeholder="nome@sejusc.rj.gov.br"
              value={form.email}
              onChange={update("email")}
            />
          </div>
        </label>

        <div className="employee-form-actions">
          <Button type="button" variant="ghost" onClick={handleClose} disabled={loading}>
            Cancelar
          </Button>
          <Button type="submit" variant="primary" disabled={loading}>
            {loading ? "Salvando..." : "Cadastrar"}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
