import { useCallback, useEffect, useMemo, useState } from "react"
import { toast } from "sonner"
import { CakeIcon, CalendarClock, Loader2, Plus, Umbrella, UserCheck, Users } from "lucide-react"
import { Card } from "../components/ui/Card"
import { StatCard } from "../components/ui/StatCard"
import { Button } from "../components/ui/Button"
import { Pagination } from "../components/ui/Pagination"
import { EmployeeFormModal } from "../components/employees/EmployeeFormModal"
import { useAuth } from "../context/AuthContext"
import { dashboardApi } from "../lib/dashboardApi"
import { configuracoesApi } from "../lib/configuracoesApi"
import { getShowAniversariantes } from "../lib/preferences"
import { PLACEHOLDER_TEXT } from "../styles/uiClasses"

const ANIVERSARIANTES_PER_PAGE = 5

export function Dashboard() {
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"

  const [metricas, setMetricas] = useState(null)
  const [loading, setLoading] = useState(true)
  const [aniversariantesPage, setAniversariantesPage] = useState(1)
  const [painelBiUrl, setPainelBiUrl] = useState(null)
  const [addModalOpen, setAddModalOpen] = useState(false)
  const showAniversariantes = getShowAniversariantes()

  const fetchMetricas = useCallback(() => {
    setLoading(true)
    return dashboardApi
      .metricas()
      .then((data) => {
        setMetricas(data)
        setAniversariantesPage(1)
      })
      .catch((error) => {
        toast.error(error.message || "Não foi possível carregar as métricas do painel.")
      })
      .finally(() => {
        setLoading(false)
      })
  }, [])

  useEffect(() => {
    let cancelled = false
    fetchMetricas()

    // A URL do painel BI é uma configuração global (ver Configuracoes.jsx)
    // — falha silenciosa aqui não deve travar o resto do Dashboard, só o
    // card do BI fica sem carregar.
    configuracoesApi
      .get()
      .then((data) => {
        if (!cancelled) setPainelBiUrl(data?.painel_bi_url || null)
      })
      .catch(() => {})

    return () => {
      cancelled = true
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const aniversariantes = useMemo(() => metricas?.aniversariantes_do_mes ?? [], [metricas])
  const aniversariantesTotalPages = Math.max(1, Math.ceil(aniversariantes.length / ANIVERSARIANTES_PER_PAGE))
  const aniversariantesPageItems = useMemo(() => {
    const start = (aniversariantesPage - 1) * ANIVERSARIANTES_PER_PAGE
    return aniversariantes.slice(start, start + ANIVERSARIANTES_PER_PAGE)
  }, [aniversariantes, aniversariantesPage])

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 className="mb-1 font-heading text-xl font-bold text-[var(--color-text-h)]">Visão geral</h2>
          <p className="text-[13px] text-[var(--color-text)]">
            Resumo das atividades do setor de Recursos Humanos.
          </p>
        </div>
        {canWrite && (
          <Button variant="primary" icon={Plus} onClick={() => setAddModalOpen(true)}>
            Novo Funcionário
          </Button>
        )}
      </div>

      {loading ? (
        <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
          <Loader2 size={18} className="animate-spin" />
          Carregando métricas...
        </div>
      ) : (
        <>
          <div className="grid grid-cols-[repeat(auto-fit,minmax(200px,1fr))] gap-4">
            <StatCard icon={Users} label="Funcionários ativos" value={metricas?.funcionarios_ativos ?? "—"} variant="info" />
            <StatCard icon={UserCheck} label="Estagiários ativos" value={metricas?.estagiarios_ativos ?? "—"} variant="secondary" />
            <StatCard icon={Umbrella} label="Funcionários em férias" value={metricas?.funcionarios_em_ferias ?? "—"} variant="warning" />
            <StatCard
              icon={CalendarClock}
              label="Estágios vencendo em 30 dias"
              value={metricas?.estagios_vencendo_em_30_dias?.length ?? "—"}
              variant="error"
            />
          </div>

          {showAniversariantes && (
          <Card title="Aniversariantes do mês" description="Funcionários que fazem aniversário este mês.">
            {aniversariantes.length === 0 ? (
              <p className={PLACEHOLDER_TEXT}>Nenhum aniversariante este mês.</p>
            ) : (
              <>
                <div className="flex flex-col gap-1">
                  {aniversariantesPageItems.map((pessoa) => (
                    <div key={pessoa.id} className="flex items-center gap-3 rounded-xl px-2 py-2 hover:bg-[var(--color-surface-alt)]">
                      <CakeIcon size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
                      <span className="min-w-0 flex-1 truncate text-sm text-[var(--color-text-h)]">
                        {pessoa.nome} <span className="text-[var(--color-text-muted)]">· {pessoa.cargo || "—"}</span>
                      </span>
                      <span className="flex-shrink-0 text-xs font-semibold text-[var(--color-text-muted)]">dia {pessoa.dia}</span>
                    </div>
                  ))}
                </div>
                {aniversariantesTotalPages > 1 && (
                  <div className="mt-3 flex items-center justify-between gap-3 border-t border-[var(--color-border-light)] pt-3">
                    <span className="text-xs text-[var(--color-text-muted)]">
                      {aniversariantes.length} no total · página {aniversariantesPage} de {aniversariantesTotalPages}
                    </span>
                    <Pagination page={aniversariantesPage} totalPages={aniversariantesTotalPages} onChange={setAniversariantesPage} />
                  </div>
                )}
              </>
            )}
          </Card>
          )}

          {metricas?.estagios_vencendo_em_30_dias?.length > 0 && (
            <Card title="Estágios vencendo em 30 dias" description="Contratos de estágio próximos do fim.">
              <div className="flex flex-col gap-1">
                {metricas.estagios_vencendo_em_30_dias.map((pessoa) => (
                  <div key={pessoa.id} className="flex items-center gap-3 rounded-xl px-2 py-2 hover:bg-[var(--color-surface-alt)]">
                    <span className="min-w-0 flex-1 truncate text-sm text-[var(--color-text-h)]">
                      {pessoa.nome} <span className="text-[var(--color-text-muted)]">· {pessoa.cargo || "—"}</span>
                    </span>
                    <span className="flex-shrink-0 text-xs font-semibold text-[var(--color-text-muted)]">
                      até {pessoa.data_fim_estagio}
                    </span>
                  </div>
                ))}
              </div>
            </Card>
          )}

          <Card title="Painel Power BI" description="Relatório interativo com indicadores do setor.">
            <div className="relative aspect-video overflow-hidden rounded-xl bg-[var(--color-surface-alt)]">
              {painelBiUrl ? (
                <iframe
                  title="Painel Power BI"
                  src={painelBiUrl}
                  allowFullScreen
                  className="absolute inset-0 h-full w-full border-0"
                />
              ) : (
                <p className={`${PLACEHOLDER_TEXT} flex h-full items-center justify-center px-4 text-center`}>
                  URL do painel não configurada. Um administrador pode defini-la em Configurações.
                </p>
              )}
            </div>
          </Card>
        </>
      )}

      <EmployeeFormModal
        open={addModalOpen}
        onClose={() => setAddModalOpen(false)}
        funcionario={null}
        onSuccess={fetchMetricas}
      />
    </div>
  )
}
