import { useCallback, useEffect, useRef, useState } from "react"
import { toast } from "sonner"
import { Loader2 } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Pagination } from "../../components/ui/Pagination"
import { auditLogsApi } from "../../lib/auditLogsApi"
import { FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../../styles/uiClasses"

const ACAO_LABELS = {
  criar: "Criado",
  atualizar: "Atualizado",
  excluir: "Excluído",
  restaurar: "Restaurado",
  login: "Login",
  login_falhou: "Login falhou",
  trocar_senha: "Senha trocada",
  resetar_senha: "Senha redefinida",
  trocar_papel: "Papel alterado",
}

const ENTIDADE_LABELS = {
  funcionario: "Funcionário",
  estagiario: "Estagiário",
  usuario: "Usuário",
  beneficiario: "Beneficiário",
  ferias: "Férias",
  transferencia: "Transferência",
  sessao: "Sessão",
}

const LIMIT = 30

export function Auditoria() {
  const [filters, setFilters] = useState({ acao: "", entidade: "" })
  const [offset, setOffset] = useState(0)
  const [items, setItems] = useState([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [fetching, setFetching] = useState(false)
  const hasLoadedOnce = useRef(false)

  const fetchLogs = useCallback(async () => {
    setFetching(true)
    try {
      const data = await auditLogsApi.list({
        acao: filters.acao || undefined,
        entidade: filters.entidade || undefined,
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

  const page = Math.floor(offset / LIMIT) + 1
  const totalPages = Math.max(1, Math.ceil(total / LIMIT))

  return (
    <Card title="Auditoria" description="Registro técnico de todas as ações realizadas no sistema.">
      <div className="mb-4 flex flex-wrap items-center gap-3">
        <div className={`w-full sm:w-56 ${FIELD_WRAP}`}>
          <select
            value={filters.acao}
            onChange={(event) => {
              setOffset(0)
              setFilters((f) => ({ ...f, acao: event.target.value }))
            }}
            className={FIELD_INPUT}
          >
            <option value="">Todas as ações</option>
            {Object.entries(ACAO_LABELS).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </div>
        <div className={`w-full sm:w-56 ${FIELD_WRAP}`}>
          <select
            value={filters.entidade}
            onChange={(event) => {
              setOffset(0)
              setFilters((f) => ({ ...f, entidade: event.target.value }))
            }}
            className={FIELD_INPUT}
          >
            <option value="">Todas as entidades</option>
            {Object.entries(ENTIDADE_LABELS).map(([value, label]) => (
              <option key={value} value={value}>
                {label}
              </option>
            ))}
          </select>
        </div>
        {fetching && !loading && <Loader2 size={16} className="flex-shrink-0 animate-spin text-[var(--color-text-muted)]" />}
      </div>

      {loading ? (
        <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
          <Loader2 size={18} className="animate-spin" />
          Carregando...
        </div>
      ) : items.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhum registro de auditoria encontrado.</p>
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
                  {["Data/Hora", "Ação", "Entidade", "Usuário", "Mensagem", "IP"].map((heading) => (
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
                {items.map((log) => (
                  <tr key={log.id}>
                    <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top whitespace-nowrap text-[var(--color-text)]">
                      {new Date(log.created_at).toLocaleString("pt-BR")}
                    </td>
                    <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top font-semibold whitespace-nowrap text-[var(--color-text-h)]">
                      {ACAO_LABELS[log.acao] ?? log.acao}
                    </td>
                    <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top whitespace-nowrap text-[var(--color-text)]">
                      {ENTIDADE_LABELS[log.entidade] ?? log.entidade}
                      {log.entidade_id ? ` #${log.entidade_id}` : ""}
                    </td>
                    <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top whitespace-nowrap text-[var(--color-text)]">
                      {log.usuario_nome || "—"}
                    </td>
                    <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top text-[var(--color-text)]">
                      {log.mensagem}
                    </td>
                    <td className="border-b border-[var(--color-border-light)] px-3 py-2.5 align-top whitespace-nowrap text-[var(--color-text-muted)]">
                      {log.ip_address}
                    </td>
                  </tr>
                ))}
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
