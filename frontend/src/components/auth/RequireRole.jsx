import { useEffect, useRef } from "react"
import { Navigate, Outlet } from "react-router-dom"
import { toast } from "sonner"
import { useAuth } from "../../context/AuthContext"

// Bloqueia uma rota por papel (ex.: /administracao/* só admin,
// /historico só admin+secretaria). Fica dentro de <ProtectedRoute>, então
// aqui já sabemos que o usuário está autenticado — só falta o papel.
export function RequireRole({ roles }) {
  const { user } = useAuth()
  const warned = useRef(false)
  const allowed = roles.includes(user?.role)

  useEffect(() => {
    if (!allowed && !warned.current) {
      warned.current = true
      toast.error("Você não tem permissão para acessar essa página.")
    }
  }, [allowed])

  if (!allowed) {
    return <Navigate to="/" replace />
  }

  return <Outlet />
}
