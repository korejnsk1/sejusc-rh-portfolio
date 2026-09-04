import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Check, Copy, RefreshCw } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { usuariosApi } from "../../lib/usuariosApi"
import { generatePassword } from "../../lib/generatePassword"
import { copyToClipboard } from "../../lib/clipboard"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT } from "../../styles/uiClasses"

export function ResetUserPasswordModal({ usuario, onClose, onSuccess }) {
  const [password, setPassword] = useState("")
  const [copied, setCopied] = useState(false)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (usuario) {
      setPassword(generatePassword())
      setCopied(false)
    }
  }, [usuario])

  async function handleCopy() {
    const ok = await copyToClipboard(password)
    if (ok) {
      setCopied(true)
      toast.success("Senha copiada para a área de transferência.")
    } else {
      toast.error("Não foi possível copiar a senha.")
    }
  }

  function handleRegenerate() {
    setPassword(generatePassword())
    setCopied(false)
  }

  async function handleConfirm() {
    if (!usuario) return

    setLoading(true)
    try {
      await usuariosApi.resetPassword(usuario.id, password)
      toast.success(`Senha de ${usuario.nome} redefinida com sucesso.`)
      onSuccess?.()
      onClose()
    } catch (error) {
      toast.error(error.message || "Não foi possível redefinir a senha.")
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal open={Boolean(usuario)} onClose={onClose} title="Redefinir senha">
      {usuario && (
        <div className="flex flex-col gap-4">
          <p className="text-sm text-[var(--color-text)]">
            Nova senha temporária para <strong className="text-[var(--color-text-h)]">{usuario.nome}</strong>. Repasse
            essa senha ao usuário por um canal seguro — ele será obrigado a trocá-la no próximo login.
          </p>

          <label className={FIELD_LABEL}>
            <span>Nova senha</span>
            <div className={FIELD_WRAP}>
              <input type="text" readOnly value={password} className={`${FIELD_INPUT} font-mono tracking-wide`} />
              <button
                type="button"
                className="flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-[var(--color-text-muted)] transition-colors hover:text-[var(--color-text-h)]"
                onClick={handleRegenerate}
                aria-label="Gerar outra senha"
                title="Gerar outra senha"
              >
                <RefreshCw size={16} />
              </button>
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
            <Button type="button" variant="ghost" onClick={onClose} disabled={loading}>
              Cancelar
            </Button>
            <Button type="button" variant="primary" onClick={handleConfirm} disabled={loading}>
              {loading ? "Redefinindo..." : "Confirmar redefinição"}
            </Button>
          </div>
        </div>
      )}
    </Modal>
  )
}
