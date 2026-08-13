import { useState } from "react"
import { toast } from "sonner"
import { Eye, EyeOff } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { useEmployees } from "../../context/EmployeesContext"
import { useHistory } from "../../context/HistoryContext"
import { useAuth } from "../../context/AuthContext"
import { maskCPF, onlyDigits } from "../../lib/masks"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, FIELD_TOGGLE } from "../../styles/uiClasses"

const initialState = { name: "", cpf: "", password: "", confirmPassword: "" }

export function AddUserModal({ open, onClose }) {
  const { employees, addEmployee } = useEmployees()
  const { logEvent } = useHistory()
  const { user } = useAuth()
  const [form, setForm] = useState(initialState)
  const [showPassword, setShowPassword] = useState(false)
  const [loading, setLoading] = useState(false)

  function handleClose() {
    setForm(initialState)
    setShowPassword(false)
    onClose()
  }

  async function handleSubmit(event) {
    event.preventDefault()

    const cpfDigits = onlyDigits(form.cpf)

    if (!form.name.trim() || cpfDigits.length !== 11) {
      toast.error("Preencha nome completo e CPF válidos.")
      return
    }
    if (form.password.length < 6) {
      toast.error("A senha deve ter ao menos 6 caracteres.")
      return
    }
    if (form.password !== form.confirmPassword) {
      toast.error("As senhas não coincidem.")
      return
    }
    if (employees.some((employee) => onlyDigits(employee.cpf) === cpfDigits)) {
      toast.error("Já existe um usuário cadastrado com esse CPF.")
      return
    }

    setLoading(true)
    await new Promise((resolve) => setTimeout(resolve, 500))

    addEmployee({
      name: form.name.trim(),
      cpf: form.cpf,
      password: form.password,
      role: "",
      department: "",
      phone: "",
      email: "",
      employmentType: "funcionario",
    })
    logEvent({
      type: "employee_added",
      title: "Novo usuário cadastrado",
      description: `${form.name.trim()} recebeu acesso ao sistema.`,
      actor: user?.name ?? "Sistema",
    })

    setLoading(false)
    toast.success(`${form.name.trim()} cadastrado(a) com sucesso.`)
    handleClose()
  }

  return (
    <Modal open={open} onClose={handleClose} title="Novo usuário">
      <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
        <label className={FIELD_LABEL}>
          <span>Nome completo</span>
          <div className={FIELD_WRAP}>
            <input
              type="text"
              placeholder="Nome do usuário"
              value={form.name}
              onChange={(event) => setForm((f) => ({ ...f, name: event.target.value }))}
              className={FIELD_INPUT}
            />
          </div>
        </label>

        <label className={FIELD_LABEL}>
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

        <label className={FIELD_LABEL}>
          <span>Senha</span>
          <div className={FIELD_WRAP}>
            <input
              type={showPassword ? "text" : "password"}
              placeholder="Mínimo de 6 caracteres"
              value={form.password}
              onChange={(event) => setForm((f) => ({ ...f, password: event.target.value }))}
              autoComplete="new-password"
              className={FIELD_INPUT}
            />
            <button
              type="button"
              className={FIELD_TOGGLE}
              onClick={() => setShowPassword((v) => !v)}
              aria-label={showPassword ? "Ocultar senha" : "Mostrar senha"}
            >
              {showPassword ? <EyeOff size={16} /> : <Eye size={16} />}
            </button>
          </div>
        </label>

        <label className={FIELD_LABEL}>
          <span>Confirmar senha</span>
          <div className={FIELD_WRAP}>
            <input
              type={showPassword ? "text" : "password"}
              placeholder="Repita a senha"
              value={form.confirmPassword}
              onChange={(event) => setForm((f) => ({ ...f, confirmPassword: event.target.value }))}
              autoComplete="new-password"
              className={FIELD_INPUT}
            />
          </div>
        </label>

        <div className="mt-1 flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={handleClose} disabled={loading}>
            Cancelar
          </Button>
          <Button type="submit" variant="primary" disabled={loading}>
            {loading ? "Cadastrando..." : "Cadastrar usuário"}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
