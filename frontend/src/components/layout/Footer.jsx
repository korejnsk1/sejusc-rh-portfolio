import { Link } from "react-router-dom"
import { Code2 } from "lucide-react"

export function Footer() {
  return (
    <footer className="flex h-9 flex-shrink-0 items-center justify-center border-t border-[var(--color-border)] bg-[var(--color-surface)] px-4 text-center">
      <Link
        to="/equipe"
        className="flex items-center gap-1.5 text-[12px] font-medium text-[var(--color-text-muted)] no-underline transition-colors hover:text-sky-600"
      >
        <Code2 size={13} className="flex-shrink-0" />
        Desenvolvido pela Gerência de Tecnologia da Informação - GTI · SEJUSC
      </Link>
    </footer>
  )
}
