import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Check, Loader2 } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Button } from "../../components/ui/Button"
import { Switch } from "../../components/ui/Switch"
import { useTheme } from "../../context/ThemeContext"
import { configuracoesApi } from "../../lib/configuracoesApi"
import { getShowAniversariantes, setShowAniversariantes } from "../../lib/preferences"
import { FIELD_WRAP, FIELD_INPUT } from "../../styles/uiClasses"

const ROW = "flex items-center justify-between gap-4 border-b border-[var(--color-border-light)] py-3.5 last:border-b-0"
const ROW_TITLE = "text-sm font-semibold text-[var(--color-text-h)]"
const ROW_DESCRIPTION = "text-xs text-[var(--color-text-muted)]"

export function Configuracoes() {
  const { theme, toggleTheme } = useTheme()
  const [showAniversariantes, setShowAniversariantesState] = useState(getShowAniversariantes)

  const [painelBiUrl, setPainelBiUrl] = useState("")
  const [savedUrl, setSavedUrl] = useState("")
  const [loadingUrl, setLoadingUrl] = useState(true)
  const [savingUrl, setSavingUrl] = useState(false)

  useEffect(() => {
    let cancelled = false
    configuracoesApi
      .get()
      .then((data) => {
        if (cancelled) return
        setPainelBiUrl(data?.painel_bi_url ?? "")
        setSavedUrl(data?.painel_bi_url ?? "")
      })
      .catch((error) => toast.error(error.message || "Não foi possível carregar as configurações."))
      .finally(() => {
        if (!cancelled) setLoadingUrl(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  function handleToggleAniversariantes(checked) {
    setShowAniversariantesState(checked)
    setShowAniversariantes(checked)
  }

  async function handleConfirmPainelBI() {
    const trimmed = painelBiUrl.trim()
    if (!/^https?:\/\/.+/.test(trimmed)) {
      toast.error("Informe uma URL válida, começando com http:// ou https://.")
      return
    }
    setSavingUrl(true)
    try {
      await configuracoesApi.updatePainelBI(trimmed)
      setSavedUrl(trimmed)
      toast.success("URL do painel Power BI atualizada para todos os usuários.")
    } catch (error) {
      toast.error(error.message || "Não foi possível atualizar a URL do painel.")
    } finally {
      setSavingUrl(false)
    }
  }

  const hasUnsavedChanges = painelBiUrl.trim() !== savedUrl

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
            <span className={ROW_TITLE}>Aniversariantes do mês</span>
            <span className={ROW_DESCRIPTION}>Mostra ou oculta o card de aniversariantes no seu Dashboard.</span>
          </div>
          <Switch checked={showAniversariantes} onChange={handleToggleAniversariantes} />
        </div>

        <div className="flex flex-col gap-2 py-3.5">
          <div className="flex flex-col gap-0.5">
            <span className={ROW_TITLE}>Painel Power BI</span>
            <span className={ROW_DESCRIPTION}>
              URL do relatório embutido no Dashboard — vale para todos os usuários do sistema.
            </span>
          </div>
          <div className="flex flex-wrap items-center gap-2 pt-1">
            <div className={`min-w-[260px] flex-1 ${FIELD_WRAP}`}>
              <input
                type="url"
                placeholder="https://app.powerbi.com/view?r=..."
                value={painelBiUrl}
                onChange={(event) => setPainelBiUrl(event.target.value)}
                disabled={loadingUrl}
                className={FIELD_INPUT}
              />
            </div>
            <Button
              type="button"
              variant="primary"
              disabled={loadingUrl || savingUrl || !hasUnsavedChanges}
              onClick={handleConfirmPainelBI}
              className="flex-shrink-0"
            >
              {savingUrl ? <Loader2 size={16} className="animate-spin" /> : <Check size={16} />}
              {savingUrl ? "Salvando..." : "Confirmar"}
            </Button>
          </div>
        </div>
      </div>
    </Card>
  )
}
