import { ChevronLeft, ChevronRight } from "lucide-react"

const NAV_BUTTON =
  "flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-lg text-[var(--color-text)] transition-all duration-150 hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)] disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:bg-transparent active:scale-90"

const PAGE_BUTTON_BASE =
  "flex h-8 min-w-8 flex-shrink-0 items-center justify-center rounded-lg px-2 text-[13px] font-semibold transition-all duration-150 active:scale-90"

// Monta a lista de páginas com reticências (ex.: 1 … 4 5 6 … 12), sempre
// mostrando a primeira, a última e uma vizinhança da página atual.
function getPageItems(current, total) {
  const delta = 1
  const items = []
  let last = 0

  for (let i = 1; i <= total; i++) {
    if (i === 1 || i === total || (i >= current - delta && i <= current + delta)) {
      if (last && i - last === 2) items.push(last + 1)
      else if (last && i - last > 2) items.push("…")
      items.push(i)
      last = i
    }
  }
  return items
}

export function Pagination({ page, totalPages, onChange }) {
  if (totalPages <= 1) return null

  return (
    <div className="flex items-center gap-1">
      <button type="button" className={NAV_BUTTON} disabled={page <= 1} onClick={() => onChange(page - 1)} aria-label="Página anterior">
        <ChevronLeft size={16} />
      </button>

      {getPageItems(page, totalPages).map((item, index) =>
        item === "…" ? (
          <span key={`dots-${index}`} className="px-1 text-[13px] text-[var(--color-text-muted)]">
            …
          </span>
        ) : (
          <button
            key={item}
            type="button"
            onClick={() => onChange(item)}
            aria-current={item === page ? "page" : undefined}
            className={[
              PAGE_BUTTON_BASE,
              item === page
                ? "bg-sky-800 text-white dark:bg-sky-600"
                : "text-[var(--color-text)] hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)]",
            ].join(" ")}
          >
            {item}
          </button>
        ),
      )}

      <button
        type="button"
        className={NAV_BUTTON}
        disabled={page >= totalPages}
        onClick={() => onChange(page + 1)}
        aria-label="Próxima página"
      >
        <ChevronRight size={16} />
      </button>
    </div>
  )
}
