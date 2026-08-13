import { useEffect } from "react"
import { X } from "lucide-react"

const SIZES = {
  md: "max-w-[400px]",
  lg: "max-w-[540px]",
}

export function Modal({ open, onClose, title, children, size = "md" }) {
  useEffect(() => {
    if (!open) return
    function handleKey(event) {
      if (event.key === "Escape") onClose()
    }
    window.addEventListener("keydown", handleKey)
    return () => window.removeEventListener("keydown", handleKey)
  }, [open, onClose])

  if (!open) return null

  return (
    <div
      className="animate-fade-in fixed inset-0 z-[200] flex items-center justify-center bg-slate-950/60 p-6 backdrop-blur-[2px]"
      onClick={onClose}
    >
      <div
        className={[
          "animate-scale-in w-full rounded-3xl border border-[var(--color-border-light)] bg-[var(--color-surface)] p-6 shadow-[var(--shadow-pop)]",
          SIZES[size] ?? SIZES.md,
        ].join(" ")}
        onClick={(event) => event.stopPropagation()}
      >
        <div className="mb-4 flex items-center justify-between">
          <h2 className="font-heading text-[17px] font-bold text-[var(--color-text-h)]">{title}</h2>
          <button
            type="button"
            className="inline-flex h-[30px] w-[30px] items-center justify-center rounded-lg text-[var(--color-text)] transition-all duration-150 hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)] active:scale-90"
            onClick={onClose}
            aria-label="Fechar"
          >
            <X size={18} />
          </button>
        </div>
        <div>{children}</div>
      </div>
    </div>
  )
}
