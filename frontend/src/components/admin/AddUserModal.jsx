import { useState } from "react"
import { toast } from "sonner"
import { Eye, EyeOff } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { useHistory } from "../../context/HistoryContext"
import { useAuth } from "../../context/AuthContext"
import { usuariosApi } from "../../lib/usuariosApi"
import { maskCPF, onlyDigits } from "../../lib/masks"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, FIELD_TOGGLE } from "../../styles/uiClasses"

const ROLES = [
  { value: "admin", label: "Administrador" },
  { value: "rh", label: "RH" },
  { value: "secretaria", label: "Secretaria (somente leitura)" },
]

const initialState = { nome: "", matricula: "", cpf: "", cargo: "", role: "", senha: "", confirmSenha: "" }

export function AddUserModal({ open, onClose, onSuccess }) {
  const { logEvent } = useHistory()
  const { user } = useAuth()
  const [form, setForm] = useState(initialState)
  const [showPassword, setShowPassword] = useState(false)
  const [loading, setLoading] = useState(false)

  const isAdmin = user?.role === "admin"

  function handleClose() {
    setForm(initialState)
    setShowPassword(false)
    onClose()
  }

  async function handleSubmit(event) {
    event.preventDefault()

    if (!isAdmin) {
      toast.error("Apenas administradores podem cadastrar usuários.")
      return
    }

    const nome = form.nome.trim()
    const matricula = form.matricula.trim()
    const cpfDigits = onlyDigits(form.cpf)

    if (!nome || !matricula) {
      toast.error("Preencha nome completo e matrícula.")
      return
    }
    if (cpfDigits.length !== 11) {
      toast.error("Informe um CPF válido.")
      return
    }
    if (!form.role) {
      toast.error("Selecione o papel do usuário.")
      return
    }
    if (form.senha.length < 8) {
      toast.error("A senha deve ter ao menos 8 caracteres.")
      return
    }
    if (form.senha !== form.confirmSenha) {
      toast.error("As senhas não coincidem.")
      return
    }

    setLoading(true)
    try {
      await usuariosApi.create({
        nome,
        matricula,
        senha: form.senha,
        role: form.role,
        cargo: form.cargo.trim() || undefined,
        cpf: form.cpf,
      })
      logEvent({
        type: "user_added",
        title: "Novo usuário cadastrado",
        description: `${nome} recebeu acesso ao sistema como ${ROLES.find((r) => r.value === form.role)?.label}.`,
        actor: user?.name ?? "Sistema",
      })
      toast.success(`${nome} cadastrado(a) com sucesso.`)
      onSuccess?.()
      handleClose()
    } catch (error) {
      toast.error(error.message || "Não foi possível cadastrar o usuário.")
    } finally {
      setLoading(false)
    }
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
              value={form.nome}
              onChange={(event) => setForm((f) => ({ ...f, nome: event.target.value }))}
              className={FIELD_INPUT}
            />
          </div>
        </label>

        <div className="grid grid-cols-2 gap-3">
          <label className={FIELD_LABEL}>
            <span>Matrícula</span>
            <div className={FIELD_WRAP}>
              <input
                type="text"
                placeholder="Ex.: rh1"
                value={form.matricula}
                onChange={(event) => setForm((f) => ({ ...f, matricula: event.target.value }))}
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
        </div>

        <div className="grid grid-cols-2 gap-3">
          <label className={FIELD_LABEL}>
            <span>Papel</span>
            <div className={FIELD_WRAP}>
              <select
                value={form.role}
                onChange={(event) => setForm((f) => ({ ...f, role: event.target.value }))}
                className={FIELD_INPUT}
              >
                <option value="" disabled>
                  Selecione
                </option>
                {ROLES.map((role) => (
                  <option key={role.value} value={role.value}>
                    {role.label}
                  </option>
                ))}
              </select>
            </div>
          </label>

          <label className={FIELD_LABEL}>
            <span>Cargo (opcional)</span>
            <div className={FIELD_WRAP}>
              <input
                type="text"
                placeholder="Ex.: Analista de RH"
                value={form.cargo}
                onChange={(event) => setForm((f) => ({ ...f, cargo: event.target.value }))}
                className={FIELD_INPUT}
              />
            </div>
          </label>
        </div>

        <label className={FIELD_LABEL}>
          <span>Senha temporária</span>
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
              value={form.confirmSenha}
              onChange={(event) => setForm((f) => ({ ...f, confirmSenha: event.target.value }))}
              autoComplete="new-password"
              className={FIELD_INPUT}
            />
          </div>
        </label>

        <p className="text-xs text-[var(--color-text-muted)]">
          O usuário entra com CPF + esta senha temporária e é obrigado a trocá-la no primeiro acesso.
        </p>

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
