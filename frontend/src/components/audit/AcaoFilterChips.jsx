import { ACAO_META, TONE_CLASSES } from "../../lib/auditMeta"

const CHIP_BASE =
  "inline-flex items-center gap-1.5 rounded-full border border-transparent px-3 py-1.5 text-[12.5px] font-semibold transition-all duration-150 active:scale-95"

// Chips de ação clicáveis — mesmo filtro `?acao=` que o backend já aceita
// (ver audit_log_handler.go), só que em vez de um <select> genérico usa a
// cor/ícone de cada ação (ACAO_META) pra virar algo escaneável de relance.
export function AcaoFilterChips({ value, onChange }) {
  return (
    <div className="flex flex-wrap gap-1.5">
      <button
        type="button"
        onClick={() => onChange("")}
        className={`${CHIP_BASE} ${
          value === ""
            ? "bg-sky-800 text-white"
            : "bg-[var(--color-surface-alt)] text-[var(--color-text-muted)] hover:text-[var(--color-text-h)]"
        }`}
      >
        Todas
      </button>
      {Object.entries(ACAO_META).map(([acao, meta]) => {
        const Icon = meta.icon
        const active = value === acao
        return (
          <button
            key={acao}
            type="button"
            onClick={() => onChange(active ? "" : acao)}
            className={`${CHIP_BASE} ${active ? TONE_CLASSES[meta.tone] : "bg-[var(--color-surface-alt)] text-[var(--color-text-muted)] hover:text-[var(--color-text-h)]"}`}
          >
            <Icon size={13} />
            {meta.label}
          </button>
        )
      })}
    </div>
  )
}
