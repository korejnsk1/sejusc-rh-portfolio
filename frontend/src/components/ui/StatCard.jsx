import "./stat-card.css"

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
    gradient: "linear-gradient(135deg, rgba(239,214,255,0.6) 0%, rgba(198,132,255,0.6) 100%)",
    text: "#27097A",
    sub: "#5119B7",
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
    <div className="stat-card" style={{ background: colors.gradient }}>
      {Icon && (
        <div className="stat-card-icon" style={{ color: colors.text }}>
          <Icon size={20} />
        </div>
      )}
      <div className="stat-card-value" style={{ color: colors.text }}>
        {value}
      </div>
      <div className="stat-card-label" style={{ color: colors.sub }}>
        {label}
      </div>
    </div>
  )
}
