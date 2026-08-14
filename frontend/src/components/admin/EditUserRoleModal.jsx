import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { useHistory } from "../../context/HistoryContext"
import { useAuth } from "../../context/AuthContext"
import { usuariosApi } from "../../lib/usuariosApi"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT } from "../../styles/uiClasses"

const ROLES = [
  { value: "admin", label: "Administrador" },
  { value: "rh", label: "RH" },
  { value: "secretaria", label: "Secretaria (somente leitura)" },
]

export function EditUserRoleModal({ usuario, onClose, onSuccess }) {
  const { logEvent } = useHistory()
  const { user } = useAuth()
  const [role, setRole] = useState("")
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (usuario) setRole(usuario.role)
  }, [usuario])

  async function handleSubmit(event) {
    event.preventDefault()
    if (!usuario) return

    setLoading(true)
    try {
      // PUT /api/usuarios/{id} é substituição completa de {nome, cargo,
      // role, ativo} — manda os 4 de volta, não um patch parcial (ver
      // API.md), mesmo só alterando role aqui.
      await usuariosApi.updateRoleStatus(usuario.id, {
        nome: usuario.nome,
        cargo: usuario.cargo,
        role,
        ativo: usuario.ativo,
      })
      logEvent({
        type: "user_updated",
        title: "Papel de usuário alterado",
        description: `${usuario.nome}: ${usuario.role} → ${role}.`,
        actor: user?.name ?? "Sistema",
      })
      toast.success(`Papel de ${usuario.nome} atualizado.`)
      onSuccess?.()
      onClose()
    } catch (error) {
      toast.error(error.message || "Não foi possível atualizar o usuário.")
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal open={Boolean(usuario)} onClose={onClose} title="Editar usuário">
      {usuario && (
        <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
          <label className={FIELD_LABEL}>
            <span>Nome</span>
            <div className={FIELD_WRAP}>
              <input type="text" readOnly value={usuario.nome} className={FIELD_INPUT} />
            </div>
          </label>

          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Matrícula</span>
              <div className={FIELD_WRAP}>
                <input type="text" readOnly value={usuario.matricula} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>CPF</span>
              <div className={FIELD_WRAP}>
                <input type="text" readOnly value={usuario.cpf ?? ""} className={FIELD_INPUT} />
              </div>
            </label>
          </div>

          <label className={FIELD_LABEL}>
            <span>Papel</span>
            <div className={FIELD_WRAP}>
              <select value={role} onChange={(event) => setRole(event.target.value)} className={FIELD_INPUT}>
                {ROLES.map((r) => (
                  <option key={r.value} value={r.value}>
                    {r.label}
                  </option>
                ))}
              </select>
            </div>
          </label>

          <div className="mt-1 flex justify-end gap-2">
            <Button type="button" variant="ghost" onClick={onClose} disabled={loading}>
              Cancelar
            </Button>
            <Button type="submit" variant="primary" disabled={loading}>
              {loading ? "Salvando..." : "Salvar alterações"}
            </Button>
          </div>
        </form>
      )}
    </Modal>
  )
}
