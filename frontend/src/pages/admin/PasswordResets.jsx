import { useState } from "react"
import { toast } from "sonner"
import { KeyRound } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Button } from "../../components/ui/Button"
import { ResetPasswordModal } from "../../components/admin/ResetPasswordModal"
import { useHistory } from "../../context/HistoryContext"
import { useAuth } from "../../context/AuthContext"
import { formatRelativeTime } from "../../lib/formatRelativeTime"
import { PLACEHOLDER_TEXT } from "../../styles/uiClasses"

export function PasswordResets() {
  const { events, logEvent } = useHistory()
  const { user } = useAuth()
  const [selectedRequest, setSelectedRequest] = useState(null)
  const resets = events.filter((event) => event.type === "access_recovery")

  function handleConfirmReset(request) {
    logEvent({
      type: "password_reset",
      title: "Senha redefinida",
      description: `Nova senha temporária gerada para ${request.actor}.`,
      actor: user?.name ?? "Sistema",
    })
    toast.success(`Senha de ${request.actor} redefinida com sucesso.`)
    setSelectedRequest(null)
  }

  return (
    <Card
      title="Redefinições de Senha"
      description="Solicitações de recuperação de acesso enviadas pelos servidores."
    >
      {resets.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhuma solicitação de redefinição no momento.</p>
      ) : (
        <div className="flex flex-col gap-1">
          {resets.map((reset) => (
            <div
              key={reset.id}
              className="flex items-center gap-4 border-b border-[var(--color-border-light)] py-3 last:border-b-0"
            >
              <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="text-sm font-semibold text-[var(--color-text-h)]">{reset.actor}</span>
                <span className="text-xs text-[var(--color-text-muted)]">
                  {reset.description} · {formatRelativeTime(reset.timestamp)}
                </span>
              </div>
              <Button variant="secondary" icon={KeyRound} onClick={() => setSelectedRequest(reset)}>
                Redefinir senha
              </Button>
            </div>
          ))}
        </div>
      )}

      <ResetPasswordModal
        request={selectedRequest}
        onClose={() => setSelectedRequest(null)}
        onConfirm={handleConfirmReset}
      />
    </Card>
  )
}
