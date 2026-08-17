import { useCallback, useEffect, useMemo, useState } from "react"
import { toast } from "sonner"
import { Loader2, Search } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { AcaoFilterChips } from "../components/audit/AcaoFilterChips"
import { AuditLogDetail } from "../components/audit/AuditLogDetail"
import { auditLogsApi } from "../lib/auditLogsApi"
import { formatRelativeTime } from "../lib/formatRelativeTime"
import { acaoMeta, entidadeLabel, TONE_CLASSES } from "../lib/auditMeta"
import { FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../styles/uiClasses"

const LIMIT = 20

function dayLabel(isoString) {
  const date = new Date(isoString)
  const today = new Date()
  const yesterday = new Date(today)
  yesterday.setDate(today.getDate() - 1)

  const sameDay = (a, b) => a.toDateString() === b.toDateString()
  if (sameDay(date, today)) return "Hoje"
  if (sameDay(date, yesterday)) return "Ontem"
  return date.toLocaleDateString("pt-BR", { day: "2-digit", month: "long", year: "numeric" })
}

export function Historico() {
  const [acao, setAcao] = useState("")
  const [search, setSearch] = useState("")
  const [events, setEvents] = useState([])
  const [total, setTotal] = useState(0)
  const [offset, setOffset] = useState(0)
  const [loading, setLoading] = useState(true)
  const [loadingMore, setLoadingMore] = useState(false)
  const [expandedId, setExpandedId] = useState(null)

  const fetchPage = useCallback(async (nextOffset, replace) => {
    if (replace) setLoading(true)
    else setLoadingMore(true)
    try {
      const data = await auditLogsApi.list({ acao: acao || undefined, limit: LIMIT, offset: nextOffset })
      const items = data?.items ?? []
      setEvents((prev) => (replace ? items : [...prev, ...items]))
      setTotal(data?.total ?? 0)
      setOffset(nextOffset)
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar o histórico.")
    } finally {
      setLoading(false)
      setLoadingMore(false)
    }
  }, [acao])

  useEffect(() => {
    setExpandedId(null)
    fetchPage(0, true)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [acao])

  const term = search.trim().toLowerCase()
  const filtered = useMemo(() => {
    if (!term) return events
    return events.filter(
      (event) => event.mensagem?.toLowerCase().includes(term) || event.usuario_nome?.toLowerCase().includes(term),
    )
  }, [events, term])

  const groups = useMemo(() => {
    const map = new Map()
    for (const event of filtered) {
      const label = dayLabel(event.created_at)
      if (!map.has(label)) map.set(label, [])
      map.get(label).push(event)
    }
    return Array.from(map.entries())
  }, [filtered])

  const hasMore = events.length < total

  return (
    <Card title="Histórico" description="Registro de atividades e alterações do sistema — mesma fonte da Auditoria.">
      <div className="mb-5 flex flex-col gap-3">
        <AcaoFilterChips value={acao} onChange={setAcao} />
        <div className={`max-w-sm ${FIELD_WRAP}`}>
          <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
          <input
            type="text"
            placeholder="Buscar por mensagem ou usuário..."
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            className={FIELD_INPUT}
          />
        </div>
      </div>

      {loading ? (
        <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
          <Loader2 size={18} className="animate-spin" />
          Carregando...
        </div>
      ) : filtered.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhuma atividade encontrada.</p>
      ) : (
        <div className="flex flex-col gap-6">
          {groups.map(([label, groupEvents]) => (
            <div key={label}>
              <p className="mb-2 text-[11px] font-bold tracking-wider text-[var(--color-text-muted)] uppercase">{label}</p>
              <ol className="m-0 flex list-none flex-col p-0">
                {groupEvents.map((event) => {
                  const meta = acaoMeta(event.acao)
                  const Icon = meta.icon
                  const isExpanded = expandedId === event.id

                  return (
                    <li
                      key={event.id}
                      className="relative flex gap-3.5 pb-6 before:absolute before:top-9 before:bottom-0 before:left-[17px] before:w-0.5 before:bg-[var(--color-border)] before:content-[''] last:pb-0 last:before:hidden"
                    >
                      <span className={`z-1 flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full ${TONE_CLASSES[meta.tone]}`}>
                        <Icon size={16} />
                      </span>
                      <div className="min-w-0 flex-1 pt-1">
                        <button
                          type="button"
                          className="w-full cursor-pointer border-0 bg-transparent p-0 text-left"
                          onClick={() => setExpandedId(isExpanded ? null : event.id)}
                        >
                          <div className="flex items-baseline justify-between gap-3">
                            <span className="text-sm font-semibold text-[var(--color-text-h)]">
                              {meta.label} · {entidadeLabel(event.entidade).toLowerCase()}
                            </span>
                            <time
                              className="flex-shrink-0 text-xs whitespace-nowrap text-[var(--color-text-muted)]"
                              title={new Date(event.created_at).toLocaleString("pt-BR")}
                            >
                              {formatRelativeTime(event.created_at)}
                            </time>
                          </div>
                          <p className="my-0.5 text-[13px] leading-relaxed text-[var(--color-text)]">{event.mensagem}</p>
                          <span className="text-xs font-semibold text-[var(--color-text-muted)]">
                            {event.usuario_nome || "Sistema"}
                          </span>
                        </button>
                        {isExpanded && (
                          <div className="mt-2.5">
                            <AuditLogDetail log={event} />
                          </div>
                        )}
                      </div>
                    </li>
                  )
                })}
              </ol>
            </div>
          ))}

          {hasMore && !term && (
            <div className="flex justify-center">
              <Button variant="secondary" onClick={() => fetchPage(offset + LIMIT, false)} disabled={loadingMore}>
                {loadingMore ? <Loader2 size={16} className="animate-spin" /> : null}
                {loadingMore ? "Carregando..." : "Carregar mais"}
              </Button>
            </div>
          )}
        </div>
      )}
    </Card>
  )
}
