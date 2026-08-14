import { Navigate, Outlet, useLocation } from "react-router-dom"
import { useAuth } from "../../context/AuthContext"
import { FirstAccessScreen } from "./FirstAccessScreen"
import { AcceptTermsScreen } from "./AcceptTermsScreen"

export function ProtectedRoute() {
  const { isAuthenticated, user } = useAuth()
  const location = useLocation()

  if (!isAuthenticated) {
    return <Navigate to="/login" replace state={{ from: location }} />
  }

  // primeiro_acesso:true — trava o resto do sistema até a troca de senha
  // (ver API.md: "o backend não bloqueia isso ainda, é o frontend que
  // precisa checar esse campo depois do login/me").
  if (user?.primeiroAcesso) {
    return <FirstAccessScreen />
  }

  // termo_aceito:false — mesma lógica, mas pro termo de uso
  // (POST /api/auth/aceitar-termo). Checado depois da troca de senha de
  // propósito: sem senha nova, nem vale a pena mostrar o termo ainda.
  if (!user?.termoAceito) {
    return <AcceptTermsScreen />
  }

  return <Outlet />
}
