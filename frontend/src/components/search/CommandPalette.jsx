import { useEffect, useState } from "react"
import { useNavigate } from "react-router-dom"
import { GraduationCap, Loader2, Search, User } from "lucide-react"
import { buscaApi } from "../../lib/buscaApi"

export function CommandPalette({ open, onClose }) {
  const navigate = useNavigate()
  const [query, setQuery] = useState("")
  const [results, setResults] = useState([])
  const [loading, setLoading] = useState(false)
  const [activeIndex, setActiveIndex] = useState(0)

  useEffect(() => {
    if (open) setQuery("")
  }, [open])

  useEffect(() => {
    setActiveIndex(0)

    const q = query.trim()
    if (!q) {
      setResults([])
      return
    }

    let cancelled = false
    setLoading(true)
    const timer = setTimeout(() => {
      buscaApi
        .search(q, 8)
        .then((data) => {
          if (!cancelled) setResults(data?.items ?? [])
        })
        .catch(() => {
          if (!cancelled) setResults([])
        })
        .finally(() => {
          if (!cancelled) setLoading(false)
        })
    }, 250)

    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [query])

  function handleSelect(item) {
    if (!item) return
    onClose()
    navigate(item.tipo === "estagiario" ? "/funcionarios" : "/funcionarios")
  }

  function handleKeyDown(event) {
    if (event.key === "Escape") {
      onClose()
    } else if (event.key === "ArrowDown") {
      event.preventDefault()
      setActiveIndex((i) => Math.min(i + 1, results.length - 1))
    } else if (event.key === "ArrowUp") {
      event.preventDefault()
      setActiveIndex((i) => Math.max(i - 1, 0))
    } else if (event.key === "Enter") {
      event.preventDefault()
      handleSelect(results[activeIndex])
    }
  }

  if (!open) return null

  return (
    <div
      className="animate-fade-in fixed inset-0 z-[200] flex items-start justify-center bg-slate-950/60 px-6 pt-[12vh] pb-6 backdrop-blur-[2px]"
      onClick={onClose}
    >
      <div
        className="animate-scale-in w-full max-w-[560px] overflow-hidden rounded-3xl border border-[var(--color-border-light)] bg-[var(--color-surface)] shadow-[var(--shadow-pop)]"
        onClick={(event) => event.stopPropagation()}
        onKeyDown={handleKeyDown}
      >
        <div className="flex items-center gap-2.5 border-b border-[var(--color-border-light)] px-4.5 py-4 text-[var(--color-text-muted)]">
          {loading ? <Loader2 size={18} className="flex-shrink-0 animate-spin" /> : <Search size={18} className="flex-shrink-0" />}
          <input
            autoFocus
            type="text"
            placeholder="Buscar funcionário ou estagiário por nome, matrícula ou cargo..."
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            className="flex-1 border-0 bg-transparent text-[15px] text-[var(--color-text-h)] outline-none"
          />
          <kbd className="rounded border border-[var(--color-border)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--color-text-muted)]">
            Esc
          </kbd>
        </div>

        <div className="flex max-h-90 flex-col gap-0.5 overflow-y-auto p-2">
          {!query.trim() ? (
            <p className="m-0 px-4 py-8 text-center text-[13px] text-[var(--color-text-muted)]">
              Digite para buscar por nome, matrícula ou cargo.
            </p>
          ) : results.length === 0 ? (
            <p className="m-0 px-4 py-8 text-center text-[13px] text-[var(--color-text-muted)]">
              {loading ? "Buscando..." : "Nenhum resultado encontrado."}
            </p>
          ) : (
            results.map((item, index) => (
              <button
                type="button"
                key={`${item.tipo}-${item.id}`}
                className={`flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-left transition-colors hover:bg-sky-800/10 dark:hover:bg-sky-400/10 ${
                  index === activeIndex ? "bg-sky-800/10 dark:bg-sky-400/10" : ""
                }`}
                onMouseEnter={() => setActiveIndex(index)}
                onClick={() => handleSelect(item)}
              >
                <span className="flex h-8 w-8 flex-shrink-0 items-center justify-center rounded-full bg-[var(--color-surface-alt)] text-sky-800 dark:text-sky-400">
                  {item.tipo === "estagiario" ? <GraduationCap size={16} /> : <User size={16} />}
                </span>
                <span className="flex min-w-0 flex-1 flex-col leading-tight">
                  <span className="text-sm font-semibold text-[var(--color-text-h)]">{item.nome}</span>
                  <span className="truncate text-xs text-[var(--color-text-muted)]">
                    {item.cargo || "Sem cargo"} · {item.secretaria_lotacao || "Sem lotação"}
                  </span>
                </span>
                <span className="flex-shrink-0 text-xs text-[var(--color-text-muted)]">
                  {item.tipo === "estagiario" ? "Estagiário" : item.matricula || "Funcionário"}
                </span>
              </button>
            ))
          )}
        </div>
      </div>
    </div>
  )
}
