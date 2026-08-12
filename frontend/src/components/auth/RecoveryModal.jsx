import { useState } from "react"
import { toast } from "sonner"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { maskCPF, maskPhone, onlyDigits } from "../../lib/masks"
import "../../styles/form.css"
import "./recovery-modal.css"

const initialState = { cpf: "", name: "", phone: "" }

export function RecoveryModal({ open, onClose }) {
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
    setLoading(false)
    toast.success("Solicitação enviada. Nossa equipe entrará em contato em breve.")
    handleClose()
  }

  return (
    <Modal open={open} onClose={handleClose} title="Recuperar acesso">
      <form className="recovery-form" onSubmit={handleSubmit}>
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
          <span>Nome completo</span>
          <div className="field-input">
            <input
              type="text"
              placeholder="Seu nome completo"
              value={form.name}
              onChange={(event) => setForm((f) => ({ ...f, name: event.target.value }))}
            />
          </div>
        </label>

        <label className="field">
          <span>Telefone para contato</span>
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

        <div className="recovery-actions">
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
