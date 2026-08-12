import { useState } from "react"
import { toast } from "sonner"
import { Card } from "../../components/ui/Card"
import { Switch } from "../../components/ui/Switch"
import { useTheme } from "../../context/ThemeContext"

const ROW = "flex items-center justify-between gap-4 border-b border-[var(--color-border-light)] py-3.5 last:border-b-0"
const ROW_TITLE = "text-sm font-semibold text-[var(--color-text-h)]"
const ROW_DESCRIPTION = "text-xs text-[var(--color-text-muted)]"

export function Configuracoes() {
  const { theme, toggleTheme } = useTheme()
  const [emailNotifications, setEmailNotifications] = useState(true)
  const [twoFactor, setTwoFactor] = useState(false)

  function handleEmailChange(value) {
    setEmailNotifications(value)
    toast.success(value ? "Notificações por e-mail ativadas." : "Notificações por e-mail desativadas.")
  }

  function handleTwoFactorChange(value) {
    setTwoFactor(value)
    toast.success(value ? "Autenticação em duas etapas ativada." : "Autenticação em duas etapas desativada.")
  }

  return (
    <Card title="Configuração" description="Preferências gerais do sistema.">
      <div className="flex flex-col">
        <div className={ROW}>
          <div className="flex flex-col gap-0.5">
            <span className={ROW_TITLE}>Tema escuro</span>
            <span className={ROW_DESCRIPTION}>Alterna a aparência do sistema entre claro e escuro.</span>
          </div>
          <Switch checked={theme === "dark"} onChange={toggleTheme} />
        </div>

        <div className={ROW}>
          <div className="flex flex-col gap-0.5">
            <span className={ROW_TITLE}>Notificações por e-mail</span>
            <span className={ROW_DESCRIPTION}>Receber um resumo diário das atividades do setor.</span>
          </div>
          <Switch checked={emailNotifications} onChange={handleEmailChange} />
        </div>

        <div className={ROW}>
          <div className="flex flex-col gap-0.5">
            <span className={ROW_TITLE}>Autenticação em duas etapas</span>
            <span className={ROW_DESCRIPTION}>Exige um código adicional ao efetuar login.</span>
          </div>
          <Switch checked={twoFactor} onChange={handleTwoFactorChange} />
        </div>
      </div>
    </Card>
  )
}
