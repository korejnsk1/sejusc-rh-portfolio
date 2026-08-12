import { Link } from "react-router-dom"

export function NotFound() {
  return (
    <section style={{ textAlign: "center", paddingTop: 60 }}>
      <h2>404</h2>
      <p>Página não encontrada.</p>
      <Link to="/">Voltar para o início</Link>
    </section>
  )
}
