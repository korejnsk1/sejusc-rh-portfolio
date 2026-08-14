import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Check, Copy, RefreshCw } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { generatePassword } from "../../lib/generatePassword"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT } from "../../styles/uiClasses"

export function ResetPasswordModal({ request, onClose, onConfirm }) {
  const [password, setPassword] = useState("")
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (request) {
      setPassword(generatePassword())
      setCopied(false)
    }
  }, [request])

  async function handleCopy() {
    try {
      await navigator.clipboard.writeText(password)
      setCopied(true)
      toast.success("Senha copiada para a área de transferência.")
    } catch {
      toast.error("Não foi possível copiar a senha.")
    }
  }

  function handleRegenerate() {
    setPassword(generatePassword())
    setCopied(false)
  }

  function handleConfirm() {
    onConfirm(request, password)
  }

  return (
    <Modal open={Boolean(request)} onClose={onClose} title="Redefinir senha">
      {request && (
        <div className="flex flex-col gap-4">
          <p className="text-sm text-[var(--color-text)]">
            Nova senha temporária para <strong className="text-[var(--color-text-h)]">{request.actor}</strong>. Repasse
            essa senha ao usuário por um canal seguro.
          </p>

          <label className={FIELD_LABEL}>
            <span>Nova senha</span>
            <div className={FIELD_WRAP}>
              <input type="text" readOnly value={"abc@123"} className={`${FIELD_INPUT} font-mono tracking-wide`} />
              {/* <button
                type="button"
                className="flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-[var(--color-text-muted)] transition-colors hover:text-[var(--color-text-h)]"
                onClick={handleRegenerate}
                aria-label="Gerar outra senha"
                title="Gerar outra senha"
              >
                <RefreshCw size={16} />
              </button> */}
              <button
                type="button"
                className="flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-[var(--color-text-muted)] transition-colors hover:text-[var(--color-text-h)]"
                onClick={handleCopy}
                aria-label="Copiar senha"
                title="Copiar senha"
              >
                {copied ? <Check size={16} className="text-emerald-500" /> : <Copy size={16} />}
              </button>
            </div>
          </label>

          <div className="mt-1 flex justify-end gap-2">
            <Button type="button" variant="ghost" onClick={onClose}>
              Cancelar
            </Button>
            <Button type="button" variant="primary" onClick={handleConfirm}>
              Confirmar redefinição
            </Button>
          </div>
        </div>
      )}
    </Modal>
  )
}
