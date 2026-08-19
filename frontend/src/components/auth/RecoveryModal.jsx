import { LifeBuoy } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"

// Antes era um formulário (CPF/nome/telefone) que só fingia enviar uma
// solicitação — não existe e-mail no sistema, então não havia nada de
// verdade recebendo esse pedido do outro lado. Decisão do usuário: sem
// fluxo self-service de recuperação de senha por aqui — quem esqueceu a
// senha abre um chamado no HUB GTI (sistema de chamados já usado pela
// Secretaria), categoria "Sistemas > Reset de senha RH", pra um admin
// resetar a senha por `PasswordResets.jsx` (fluxo que já existe e
// funciona, ver BACKLOG.md item 1).
export function RecoveryModal({ open, onClose }) {
  return (
    <Modal open={open} onClose={onClose} title="Recuperar acesso">
      <div className="flex flex-col items-center gap-4 py-2 text-center">
        <span className="flex h-12 w-12 flex-shrink-0 items-center justify-center rounded-full bg-sky-800/10 text-sky-800 dark:bg-sky-400/10 dark:text-sky-400">
          <LifeBuoy size={22} />
        </span>
        <div className="flex flex-col gap-1.5">
          <p className="text-sm text-[var(--color-text-h)]">
            Não há redefinição de senha automática por aqui. Abra um chamado no{" "}
            <span className="font-semibold">HUB GTI</span>, na categoria{" "}
            <span className="font-semibold">Sistemas &gt; Reset de senha RH</span>, e um administrador vai
            redefinir sua senha.
          </p>
        </div>
        <Button type="button" variant="primary" onClick={onClose} className="mt-1">
          Entendi
        </Button>
      </div>
    </Modal>
  )
}
