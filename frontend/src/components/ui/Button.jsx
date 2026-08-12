import "./button.css"

const VARIANTS = {
  primary: "btn btn-primary",
  secondary: "btn btn-secondary",
  danger: "btn btn-danger",
  ghost: "btn btn-ghost",
}

export function Button({ variant = "primary", icon: Icon, children, ...props }) {
  return (
    <button type="button" className={VARIANTS[variant] ?? VARIANTS.primary} {...props}>
      {Icon && <Icon size={16} />}
      {children}
    </button>
  )
}
