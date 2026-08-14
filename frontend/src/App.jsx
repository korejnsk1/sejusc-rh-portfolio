import { BrowserRouter, Routes, Route } from "react-router-dom"
import { Toaster } from "sonner"
import { ThemeProvider } from "./context/ThemeContext"
import { AuthProvider } from "./context/AuthContext"
import { EmployeesProvider } from "./context/EmployeesContext"
import { HistoryProvider } from "./context/HistoryContext"
import { HolidaysProvider } from "./context/HolidaysContext"
import { SectorsProvider } from "./context/SectorsContext"
import { ProtectedRoute } from "./components/auth/ProtectedRoute"
import { RequireRole } from "./components/auth/RequireRole"
import { MainLayout } from "./layouts/MainLayout"
import { Login } from "./pages/Login"
import { Equipe } from "./pages/Equipe"
import { Dashboard } from "./pages/Dashboard"
import { Frequencia } from "./pages/Frequencia"
import { Funcionarios } from "./pages/Funcionarios"
import { Calendario } from "./pages/Calendario"
import { Historico } from "./pages/Historico"
import { UsersManagement } from "./pages/admin/UsersManagement"
import { PasswordResets } from "./pages/admin/PasswordResets"
import { Auditoria } from "./pages/admin/Auditoria"
import { Configuracoes } from "./pages/admin/Configuracoes"
import { Setores } from "./pages/admin/Setores"
import { NotFound } from "./pages/NotFound"

function App() {
  return (
    <ThemeProvider>
      <AuthProvider>
        <EmployeesProvider>
          <HistoryProvider>
            <HolidaysProvider>
              <SectorsProvider>
                <BrowserRouter>
                  <Routes>
                    <Route path="/login" element={<Login />} />
                    <Route path="/equipe" element={<Equipe />} />
                    <Route element={<ProtectedRoute />}>
                      <Route element={<MainLayout />}>
                        <Route path="/" element={<Dashboard />} />
                        <Route path="/frequencia" element={<Frequencia />} />
                        <Route path="/funcionarios" element={<Funcionarios />} />
                        <Route path="/calendario" element={<Calendario />} />

                        <Route element={<RequireRole roles={["admin", "secretaria"]} />}>
                          <Route path="/historico" element={<Historico />} />
                        </Route>

                        <Route element={<RequireRole roles={["admin"]} />}>
                          <Route path="/administracao/usuarios" element={<UsersManagement />} />
                          <Route path="/administracao/senhas" element={<PasswordResets />} />
                          <Route path="/administracao/auditoria" element={<Auditoria />} />
                          <Route path="/administracao/configuracoes" element={<Configuracoes />} />
                          <Route path="/administracao/setores" element={<Setores />} />
                        </Route>

                        <Route path="*" element={<NotFound />} />
                      </Route>
                    </Route>
                  </Routes>
                  <Toaster position="top-right" richColors closeButton />
                </BrowserRouter>
              </SectorsProvider>
            </HolidaysProvider>
          </HistoryProvider>
        </EmployeesProvider>
      </AuthProvider>
    </ThemeProvider>
  )
}

export default App
