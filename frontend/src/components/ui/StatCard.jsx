const VARIANTS = {
  info: {
    gradient: "linear-gradient(135deg, rgba(202,253,245,0.6) 0%, rgba(97,243,243,0.6) 100%)",
    text: "#003768",
    sub: "#006C9C",
  },
  warning: {
    gradient: "linear-gradient(135deg, rgba(255,245,204,0.6) 0%, rgba(255,214,102,0.6) 100%)",
    text: "#7A4100",
    sub: "#B76E00",
  },
  secondary: {
    gradient: "linear-gradient(135deg, rgba(191,219,254,0.6) 0%, rgba(96,165,250,0.6) 100%)",
    text: "#0c4a6e",
    sub: "#075985",
  },
  error: {
    gradient: "linear-gradient(135deg, rgba(255,233,213,0.6) 0%, rgba(255,172,130,0.6) 100%)",
    text: "#7A0916",
    sub: "#B71D18",
  },
}

export function StatCard({ icon: Icon, label, value, variant = "info" }) {
  const colors = VARIANTS[variant] ?? VARIANTS.info

  return (
    <div
      className="flex min-h-[116px] flex-col justify-center gap-2 rounded-2xl p-5"
      style={{ background: colors.gradient }}
    >
      {Icon && (
        <div
          className="mb-0.5 flex h-[38px] w-[38px] items-center justify-center rounded-xl bg-white/45"
          style={{ color: colors.text }}
        >
          <Icon size={20} />
        </div>
      )}
      <div className="font-heading text-[26px] leading-none font-extrabold" style={{ color: colors.text }}>
        {value}
      </div>
      <div className="text-sm font-semibold" style={{ color: colors.sub }}>
        {label}
      </div>
    </div>
  )
}
