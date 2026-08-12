import { BrowserRouter, Routes, Route } from "react-router-dom"
import { ThemeProvider } from "./context/ThemeContext"
import { AuthProvider } from "./context/AuthContext"
import { EmployeesProvider } from "./context/EmployeesContext"
import { ProtectedRoute } from "./components/auth/ProtectedRoute"
import { MainLayout } from "./layouts/MainLayout"
import { Login } from "./pages/Login"
import { Dashboard } from "./pages/Dashboard"
import { Frequencia } from "./pages/Frequencia"
import { Funcionarios } from "./pages/Funcionarios"
import { Calendario } from "./pages/Calendario"
import { Historico } from "./pages/Historico"
import { NotFound } from "./pages/NotFound"

function App() {
  return (
    <ThemeProvider>
      <AuthProvider>
        <EmployeesProvider>
          <BrowserRouter>
            <Routes>
              <Route path="/login" element={<Login />} />
              <Route element={<ProtectedRoute />}>
                <Route element={<MainLayout />}>
                  <Route path="/" element={<Dashboard />} />
                  <Route path="/frequencia" element={<Frequencia />} />
                  <Route path="/funcionarios" element={<Funcionarios />} />
                  <Route path="/calendario" element={<Calendario />} />
                  <Route path="/historico" element={<Historico />} />
                  <Route path="*" element={<NotFound />} />
                </Route>
              </Route>
            </Routes>
          </BrowserRouter>
        </EmployeesProvider>
      </AuthProvider>
    </ThemeProvider>
  )
}

export default App
