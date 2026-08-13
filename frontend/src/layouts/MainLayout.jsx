import { useEffect, useState } from "react"
import { Outlet, useLocation } from "react-router-dom"
import { Toaster } from "sonner"
import { Sidebar } from "../components/layout/Sidebar"
import { Header } from "../components/layout/Header"
import { Footer } from "../components/layout/Footer"
import { CommandPalette } from "../components/search/CommandPalette"

const PAGE_TITLES = {
  "/": "Dashboard",
  "/frequencia": "Frequência",
  "/funcionarios": "Funcionários",
  "/calendario": "Calendário",
  "/historico": "Histórico",
  "/administracao/usuarios": "Gerenciamento de Usuários",
  "/administracao/setores": "Setores",
  "/administracao/senhas": "Redefinições de Senha",
  "/administracao/auditoria": "Auditoria",
  "/administracao/configuracoes": "Configuração",
}

export function MainLayout() {
  const { pathname } = useLocation()
  const title = PAGE_TITLES[pathname] ?? "SEJUSC-RH"
  const [paletteOpen, setPaletteOpen] = useState(false)

  useEffect(() => {
    function handleKeyDown(event) {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
        event.preventDefault()
        setPaletteOpen(true)
      }
    }

    window.addEventListener("keydown", handleKeyDown)
    return () => window.removeEventListener("keydown", handleKeyDown)
  }, [])

  return (
    <div className="flex h-svh w-full overflow-hidden bg-[var(--color-bg)]">
      <Sidebar />
      <div className="flex h-full min-w-0 flex-1 flex-col overflow-hidden">
        <Header title={title} onOpenSearch={() => setPaletteOpen(true)} />
        <main key={pathname} className="animate-fade-in flex-1 overflow-y-auto p-6">
          <Outlet />
        </main>
        <Footer />
      </div>
      <Toaster position="top-right" richColors closeButton />
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </div>
  )
}
