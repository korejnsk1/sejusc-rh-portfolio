import { Link } from "react-router-dom"
import "./not-found.css"

export function NotFound() {
  return (
    <section className="not-found">
      <h2>404</h2>
      <p>Página não encontrada.</p>
      <Link to="/">Voltar para o início</Link>
    </section>
  )
}
