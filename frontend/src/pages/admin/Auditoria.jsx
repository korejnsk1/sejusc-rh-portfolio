import { Fragment, useCallback, useEffect, useRef, useState } from "react"
import { toast } from "sonner"
import { ChevronDown, ChevronRight, Loader2, X } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Pagination } from "../../components/ui/Pagination"
import { AcaoFilterChips } from "../../components/audit/AcaoFilterChips"
import { AuditLogDetail } from "../../components/audit/AuditLogDetail"
import { auditLogsApi } from "../../lib/auditLogsApi"
import { usuariosApi } from "../../lib/usuariosApi"
import { acaoMeta, entidadeLabel, ENTIDADE_LABELS, TONE_CLASSES } from "../../lib/auditMeta"
import { FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT, STATUS_BADGE } from "../../styles/uiClasses"

const LIMIT = 30
const DEFAULT_FILTERS = { acao: "", entidade: "", usuario_id: "", de: "", ate: "" }

export function Auditoria() {
  const [filters, setFilters] = useState(DEFAULT_FILTERS)
  const [offset, setOffset] = useState(0)
  const [items, setItems] = useState([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [fetching, setFetching] = useState(false)
  const hasLoadedOnce = useRef(false)
  const [expandedId, setExpandedId] = useState(null)

  const [usuarios, setUsuarios] = useState([])
  useEffect(() => {
    usuariosApi.list().then(setUsuarios).catch(() => {})
  }, [])

  const fetchLogs = useCallback(async () => {
    setFetching(true)
    try {
      const data = await auditLogsApi.list({
        acao: filters.acao || undefined,
        entidade: filters.entidade || undefined,
        usuario_id: filters.usuario_id || undefined,
        de: filters.de || undefined,
        ate: filters.ate || undefined,
        limit: LIMIT,
        offset,
      })
      setItems(data?.items ?? [])
      setTotal(data?.total ?? 0)
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar a auditoria.")
    } finally {
      setFetching(false)
      setLoading(false)
      hasLoadedOnce.current = true
    }
  }, [filters, offset])

  useEffect(() => {
    fetchLogs()
  }, [fetchLogs])

  function updateFilter(patch) {
    setOffset(0)
    setExpandedId(null)
    setFilters((f) => ({ ...f, ...patch }))
  }

  const hasActiveFilters = Object.values(filters).some((v) => v !== "")
  const page = Math.floor(offset / LIMIT) + 1
  const totalPages = Math.max(1, Math.ceil(total / LIMIT))

  return (
    <Card title="Auditoria" description="Registro técnico de todas as ações realizadas no sistema.">
      <div className="mb-4 flex flex-col gap-3">
        <AcaoFilterChips value={filters.acao} onChange={(acao) => updateFilter({ acao })} />

        <div className="flex flex-wrap items-center gap-2.5">
          <div className={`w-full sm:w-48 ${FIELD_WRAP}`}>
            <select value={filters.entidade} onChange={(event) => updateFilter({ entidade: event.target.value })} className={FIELD_INPUT}>
              <option value="">Todas as entidades</option>
              {Object.entries(ENTIDADE_LABELS).map(([value, label]) => (
                <option key={value} value={value}>
                  {label}
                </option>
              ))}
            </select>
          </div>

          <div className={`w-full sm:w-52 ${FIELD_WRAP}`}>
            <select value={filters.usuario_id} onChange={(event) => updateFilter({ usuario_id: event.target.value })} className={FIELD_INPUT}>
              <option value="">Todos os usuários</option>
              {usuarios.map((usuario) => (
                <option key={usuario.id} value={usuario.id}>
                  {usuario.nome}
                </option>
              ))}
            </select>
          </div>

          <div className={`w-full sm:w-40 ${FIELD_WRAP}`}>
            <input
              type="date"
              value={filters.de}
              onChange={(event) => updateFilter({ de: event.target.value })}
              className={FIELD_INPUT}
              title="De"
            />
          </div>
          <div className={`w-full sm:w-40 ${FIELD_WRAP}`}>
            <input
              type="date"
              value={filters.ate}
              onChange={(event) => updateFilter({ ate: event.target.value })}
              className={FIELD_INPUT}
              title="Até"
            />
          </div>

          {hasActiveFilters && (
            <button
              type="button"
              onClick={() => updateFilter(DEFAULT_FILTERS)}
              className="inline-flex flex-shrink-0 items-center gap-1.5 rounded-xl px-3 py-2 text-[13px] font-semibold text-[var(--color-text-muted)] transition-colors hover:text-[var(--color-text-h)]"
            >
              <X size={14} />
              Limpar filtros
            </button>
          )}

          {fetching && !loading && <Loader2 size={16} className="flex-shrink-0 animate-spin text-[var(--color-text-muted)]" />}
        </div>
      </div>

      {loading ? (
        <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
          <Loader2 size={18} className="animate-spin" />
          Carregando...
        </div>
      ) : items.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhum registro de auditoria encontrado com os filtros selecionados.</p>
      ) : (
        <>
          <div
            className={`overflow-x-auto rounded-2xl border border-[var(--color-border-light)] transition-opacity duration-150 ${
              fetching ? "opacity-50" : "opacity-100"
            }`}
          >
            <table className="w-full border-collapse text-[13px]">
              <thead>
                <tr>
                  {["", "Data/Hora", "Ação", "Entidade", "Usuário", "Mensagem"].map((heading) => (
                    <th
                      key={heading}
                      className="border-b-2 border-[var(--color-border)] bg-[var(--color-surface-alt)] px-3 py-2.5 text-left text-xs font-semibold tracking-wide text-[var(--color-text-muted)] uppercase whitespace-nowrap"
                    >
                      {heading}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody className="[&>tr:last-child>td]:border-b-0">
                {items.map((log) => {
                  const meta = acaoMeta(log.acao)
                  const isExpanded = expandedId === log.id
                  return (
                    <Fragment key={log.id}>
                      <tr
                        className="cursor-pointer transition-colors hover:bg-[var(--color-surface-alt)]"
                        onClick={() => setExpandedId(isExpanded ? null : log.id)}
                      >
                        <td className="border-b border-[var(--color-border-light)] px-2 py-2.5 align-top text-[var(--color-text-muted)]">
                          {isExpanded ? <ChevronDown size={15} /> : <ChevronRight size={15} />}
                        </td>
                        <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top whitespace-nowrap text-[var(--color-text)]">
                          {new Date(log.created_at).toLocaleString("pt-BR")}
                        </td>
                        <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top whitespace-nowrap">
                          <span className={`${STATUS_BADGE} ${TONE_CLASSES[meta.tone]}`}>{meta.label}</span>
                        </td>
                        <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top whitespace-nowrap text-[var(--color-text)]">
                          {entidadeLabel(log.entidade)}
                          {log.entidade_id ? ` #${log.entidade_id}` : ""}
                        </td>
                        <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top whitespace-nowrap text-[var(--color-text)]">
                          {log.usuario_nome || "—"}
                        </td>
                        <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top text-[var(--color-text)]">
                          {log.mensagem}
                        </td>
                      </tr>
                      {isExpanded && (
                        <tr>
                          <td colSpan={6} className="border-b border-[var(--color-border-light)] bg-[var(--color-surface)] px-3 py-3">
                            <AuditLogDetail log={log} />
                          </td>
                        </tr>
                      )}
                    </Fragment>
                  )
                })}
              </tbody>
            </table>
          </div>

          <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
            <span className="text-xs text-[var(--color-text-muted)]">
              {total} registro{total === 1 ? "" : "s"} · página {page} de {totalPages}
            </span>
            <Pagination page={page} totalPages={totalPages} onChange={(next) => setOffset((next - 1) * LIMIT)} />
          </div>
        </>
      )}
    </Card>
  )
}
