import { useState } from "react"
import { toast } from "sonner"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { useHistory } from "../../context/HistoryContext"
import { maskCPF, maskPhone, onlyDigits } from "../../lib/masks"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT } from "../../styles/uiClasses"

const initialState = { cpf: "", name: "", phone: "" }

export function RecoveryModal({ open, onClose }) {
  const { logEvent } = useHistory()
  const [form, setForm] = useState(initialState)
  const [loading, setLoading] = useState(false)

  function handleClose() {
    setForm(initialState)
    onClose()
  }

  async function handleSubmit(event) {
    event.preventDefault()

    if (onlyDigits(form.cpf).length !== 11 || !form.name.trim() || onlyDigits(form.phone).length < 10) {
      toast.error("Preencha CPF, nome completo e telefone corretamente.")
      return
    }

    setLoading(true)
    await new Promise((resolve) => setTimeout(resolve, 800))
    logEvent({
      type: "access_recovery",
      title: "Solicitação de recuperação de acesso",
      description: `Pedido de recuperação enviado para o CPF ${form.cpf}.`,
      actor: form.name,
    })
    setLoading(false)
    toast.success("Solicitação enviada. Nossa equipe entrará em contato em breve.")
    handleClose()
  }

  return (
    <Modal open={open} onClose={handleClose} title="Recuperar acesso">
      <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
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
          <span>Nome completo</span>
          <div className={FIELD_WRAP}>
            <input
              type="text"
              placeholder="Seu nome completo"
              value={form.name}
              onChange={(event) => setForm((f) => ({ ...f, name: event.target.value }))}
              className={FIELD_INPUT}
            />
          </div>
        </label>

        <label className={FIELD_LABEL}>
          <span>Telefone para contato</span>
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

        <div className="mt-1 flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={handleClose} disabled={loading}>
            Cancelar
          </Button>
          <Button type="submit" variant="primary" disabled={loading}>
            {loading ? "Enviando..." : "Enviar solicitação"}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
