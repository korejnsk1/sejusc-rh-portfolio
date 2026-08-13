import { Link } from "react-router-dom"

export function NotFound() {
  return (
    <section className="pt-20 text-center">
      <h2 className="m-0 font-heading text-5xl font-extrabold text-sky-800 dark:text-sky-400">404</h2>
      <p className="mt-2 mb-5 text-[var(--color-text)]">Página não encontrada.</p>
      <Link to="/" className="font-semibold text-sky-800 no-underline hover:underline dark:text-sky-400">
        Voltar para o início
      </Link>
    </section>
  )
}
