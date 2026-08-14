import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Eye, EyeOff } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { useAuth } from "../../context/AuthContext"
import { useHistory } from "../../context/HistoryContext"
import { authApi } from "../../lib/authApi"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, FIELD_TOGGLE } from "../../styles/uiClasses"

const initialState = { senhaAtual: "", senha: "", confirmarSenha: "" }

export function ChangePasswordModal({ open, onClose }) {
  const { user, refreshUser } = useAuth()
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

    if (!form.senhaAtual) {
      toast.error("Informe sua senha atual.")
      return
    }
    if (form.senha.length < 8) {
      toast.error("A nova senha deve ter ao menos 8 caracteres.")
      return
    }
    if (form.senha !== form.confirmarSenha) {
      toast.error("As senhas não coincidem.")
      return
    }

    setLoading(true)
    try {
      await authApi.changePassword(form.senhaAtual, form.senha)
      await refreshUser()
      logEvent({
        type: "password_reset",
        title: "Senha alterada",
        description: `${user?.name ?? "Usuário"} redefiniu a própria senha.`,
        actor: user?.name ?? "Usuário",
      })
      toast.success("Senha redefinida com sucesso.")
      handleClose()
    } catch (error) {
      toast.error(error.message || "Não foi possível redefinir a senha.")
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal open={open} onClose={handleClose} title="Redefinir senha">
      <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
        <label className={FIELD_LABEL}>
          <span>Senha atual</span>
          <div className={FIELD_WRAP}>
            <input
              type={showPassword ? "text" : "password"}
              placeholder="Sua senha atual"
              value={form.senhaAtual}
              onChange={(event) => setForm((f) => ({ ...f, senhaAtual: event.target.value }))}
              autoComplete="current-password"
              className={FIELD_INPUT}
            />
          </div>
        </label>

        <label className={FIELD_LABEL}>
          <span>Nova senha</span>
          <div className={FIELD_WRAP}>
            <input
              type={showPassword ? "text" : "password"}
              placeholder="Mínimo de 8 caracteres"
              value={form.senha}
              onChange={(event) => setForm((f) => ({ ...f, senha: event.target.value }))}
              autoComplete="new-password"
              className={FIELD_INPUT}
            />
            <button
              type="button"
              className={FIELD_TOGGLE}
              onClick={() => setShowPassword((v) => !v)}
              aria-label={showPassword ? "Ocultar senhas" : "Mostrar senhas"}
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
              value={form.confirmarSenha}
              onChange={(event) => setForm((f) => ({ ...f, confirmarSenha: event.target.value }))}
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
