import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Eye, EyeOff } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { useEmployees } from "../../context/EmployeesContext"
import { useHistory } from "../../context/HistoryContext"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, FIELD_TOGGLE } from "../../styles/uiClasses"

const initialState = { password: "", confirmPassword: "" }

export function ChangePasswordModal({ open, onClose, employee }) {
  const { updateEmployee } = useEmployees()
  const { logEvent } = useHistory()
  const [form, setForm] = useState(initialState)
  const [showPassword, setShowPassword] = useState(false)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (!open) return
    setForm(initialState)
    setShowPassword(false)
  }, [open])

  function handleClose() {
    setForm(initialState)
    onClose()
  }

  async function handleSubmit(event) {
    event.preventDefault()
    if (!employee) return

    if (form.password.length < 6) {
      toast.error("A nova senha deve ter ao menos 6 caracteres.")
      return
    }
    if (form.password !== form.confirmPassword) {
      toast.error("As senhas não coincidem.")
      return
    }

    setLoading(true)
    await new Promise((resolve) => setTimeout(resolve, 500))

    updateEmployee(employee.id, { password: form.password })
    logEvent({
      type: "password_reset",
      title: "Senha alterada",
      description: `${employee.name} redefiniu a própria senha.`,
      actor: employee.name,
    })

    setLoading(false)
    toast.success("Senha redefinida com sucesso.")
    handleClose()
  }

  return (
    <Modal open={open} onClose={handleClose} title="Redefinir senha">
      <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
        <label className={FIELD_LABEL}>
          <span>Nova senha</span>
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
          <span>Confirmar nova senha</span>
          <div className={FIELD_WRAP}>
            <input
              type={showPassword ? "text" : "password"}
              placeholder="Repita a nova senha"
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
            {loading ? "Salvando..." : "Salvar nova senha"}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
