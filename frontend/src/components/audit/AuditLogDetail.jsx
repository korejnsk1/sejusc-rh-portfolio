import { Globe, Monitor } from "lucide-react"

function prettyJSON(raw) {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw
  }
}

// Painel de detalhe expansível de um registro de auditoria — reusado pela
// tabela (Auditoria.jsx) e pela timeline (Historico.jsx). dados_anteriores/
// dados_novos só existem pra entidades sem campo sensível (ver comentário
// no topo de internal/audit/audit.go); a maioria dos registros não tem
// nenhum dos dois, e nesse caso só mostra IP/user-agent/data completa.
export function AuditLogDetail({ log }) {
  const hasDados = log.dados_anteriores || log.dados_novos
  return (
    <div className="flex flex-col gap-3 rounded-xl bg-[var(--color-surface-alt)] p-3.5 text-[12.5px]">
      <div className="flex flex-wrap gap-x-6 gap-y-1.5 text-[var(--color-text-muted)]">
        <span>
          {new Date(log.created_at).toLocaleString("pt-BR", { dateStyle: "long", timeStyle: "medium" })}
        </span>
        {log.ip_address && (
          <span className="inline-flex items-center gap-1.5">
            <Globe size={13} /> {log.ip_address}
          </span>
        )}
        {log.user_agent && (
          <span className="inline-flex min-w-0 items-center gap-1.5">
            <Monitor size={13} className="flex-shrink-0" />
            <span className="truncate">{log.user_agent}</span>
          </span>
        )}
      </div>

      {hasDados && (
        <div className="grid gap-3 sm:grid-cols-2">
          {log.dados_anteriores && (
            <div>
              <p className="mb-1 text-[11px] font-bold tracking-wide text-[var(--color-text-muted)] uppercase">Antes</p>
              <pre className="overflow-x-auto rounded-lg bg-[var(--color-surface)] p-2.5 font-mono text-[11.5px] whitespace-pre-wrap text-[var(--color-text)]">
                {prettyJSON(log.dados_anteriores)}
              </pre>
            </div>
          )}
          {log.dados_novos && (
            <div>
              <p className="mb-1 text-[11px] font-bold tracking-wide text-[var(--color-text-muted)] uppercase">Depois</p>
              <pre className="overflow-x-auto rounded-lg bg-[var(--color-surface)] p-2.5 font-mono text-[11.5px] whitespace-pre-wrap text-[var(--color-text)]">
                {prettyJSON(log.dados_novos)}
              </pre>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
