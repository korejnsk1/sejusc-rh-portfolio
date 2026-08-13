const VARIANTS = {
  info: "info",
  warning: "warning",
  secondary: "secondary",
  error: "error",
}

export function StatCard({ icon: Icon, label, value, variant = "info" }) {
  const key = VARIANTS[variant] ?? VARIANTS.info

  return (
    <div
      className="flex min-h-[116px] flex-col justify-center gap-2 rounded-2xl p-5 transition-transform duration-200 hover:-translate-y-0.5"
      style={{ background: `var(--stat-${key}-bg)` }}
    >
      {Icon && (
        <div
          className="mb-0.5 flex h-[38px] w-[38px] items-center justify-center rounded-xl"
          style={{ color: `var(--stat-${key}-text)`, background: "var(--stat-icon-bg)" }}
        >
          <Icon size={20} />
        </div>
      )}
      <div
        className="font-heading text-[26px] leading-none font-extrabold"
        style={{ color: `var(--stat-${key}-text)` }}
      >
        {value}
      </div>
      <div className="text-sm font-semibold" style={{ color: `var(--stat-${key}-sub)` }}>
        {label}
      </div>
    </div>
  )
}
