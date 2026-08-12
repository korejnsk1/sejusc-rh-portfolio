const BASE =
  "inline-flex cursor-pointer items-center gap-2 rounded-lg px-4 py-2.5 font-heading text-sm font-semibold transition-colors disabled:cursor-not-allowed disabled:opacity-60"

const VARIANTS = {
  primary: "bg-sky-800 text-white shadow-sm shadow-sky-900/20 hover:bg-sky-900",
  secondary:
    "border border-[var(--color-border)] bg-[var(--color-surface)] text-[var(--color-text-h)] hover:bg-[var(--color-surface-hover)]",
  danger: "bg-rose-600 text-white hover:bg-rose-700",
  ghost: "bg-transparent text-[var(--color-text)] hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)]",
}

export function Button({ variant = "primary", icon: Icon, children, className, ...props }) {
  return (
    <button
      type="button"
      className={[BASE, VARIANTS[variant] ?? VARIANTS.primary, className].filter(Boolean).join(" ")}
      {...props}
    >
      {Icon && <Icon size={16} />}
      {children}
    </button>
  )
}
