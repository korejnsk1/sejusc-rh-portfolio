import { BrowserRouter, Routes, Route } from "react-router-dom"
import { Toaster } from "sonner"
import { ThemeProvider } from "./context/ThemeContext"
import { AuthProvider } from "./context/AuthContext"
import { HistoryProvider } from "./context/HistoryContext"
import { HolidaysProvider } from "./context/HolidaysContext"
import { ProtectedRoute } from "./components/auth/ProtectedRoute"
import { RequireRole } from "./components/auth/RequireRole"
import { MainLayout } from "./layouts/MainLayout"
import { Login } from "./pages/Login"
import { Equipe } from "./pages/Equipe"
import { Dashboard } from "./pages/Dashboard"
import { Frequencia } from "./pages/Frequencia"
import { Funcionarios } from "./pages/Funcionarios"
import { Estagiarios } from "./pages/Estagiarios"
import { Calendario } from "./pages/Calendario"
import { Documentos } from "./pages/Documentos"
import { Historico } from "./pages/Historico"
import { UsersManagement } from "./pages/admin/UsersManagement"
import { PasswordResets } from "./pages/admin/PasswordResets"
import { Auditoria } from "./pages/admin/Auditoria"
import { Configuracoes } from "./pages/admin/Configuracoes"
import { Setores } from "./pages/admin/Setores"
import { Templates } from "./pages/admin/Templates"
import { NotFound } from "./pages/NotFound"



function App() {
  return (
    <ThemeProvider>
      <AuthProvider>
        <HistoryProvider>
          <HolidaysProvider>
            <BrowserRouter>
              <Routes>
                <Route path="/login" element={<Login />} />
                <Route path="/equipe" element={<Equipe />} />
                <Route element={<ProtectedRoute />}>
                  <Route element={<MainLayout />}>
                    <Route path="/" element={<Dashboard />} />
                    <Route path="/frequencia" element={<Frequencia />} />
                    <Route path="/funcionarios" element={<Funcionarios />} />
                    <Route path="/estagiarios" element={<Estagiarios />} />
                    <Route path="/calendario" element={<Calendario />} />

                    <Route element={<RequireRole roles={["admin", "rh"]} />}>
                      <Route path="/documentos" element={<Documentos />} />
                    </Route>

                    <Route element={<RequireRole roles={["admin"]} />}>
                      <Route path="/historico" element={<Historico />} />
                      <Route path="/administracao/usuarios" element={<UsersManagement />} />
                      <Route path="/administracao/senhas" element={<PasswordResets />} />
                      <Route path="/administracao/auditoria" element={<Auditoria />} />
                      <Route path="/administracao/configuracoes" element={<Configuracoes />} />
                      <Route path="/administracao/setores" element={<Setores />} />
                      <Route path="/administracao/templates" element={<Templates />} />
                    </Route>

                    <Route path="*" element={<NotFound />} />
                  </Route>
                </Route>
              </Routes>
              <Toaster position="top-right" richColors closeButton />
            </BrowserRouter>
          </HolidaysProvider>
        </HistoryProvider>
      </AuthProvider>
    </ThemeProvider>
  )
}

export default App
