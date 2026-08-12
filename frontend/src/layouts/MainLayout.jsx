import { useEffect, useState } from "react"
import { Outlet, useLocation } from "react-router-dom"
import { Toaster } from "sonner"
import { Sidebar } from "../components/layout/Sidebar"
import { Header } from "../components/layout/Header"
import { CommandPalette } from "../components/search/CommandPalette"
import "./main-layout.css"

const PAGE_TITLES = {
  "/": "Dashboard",
  "/frequencia": "Frequência",
  "/funcionarios": "Funcionários",
  "/calendario": "Calendário",
  "/historico": "Histórico",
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
    <div className="app-shell">
      <Sidebar />
      <div className="app-content">
        <Header title={title} />
        <main className="app-main">
          <Outlet />
        </main>
      </div>
      <Toaster position="top-right" richColors closeButton />
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </div>
  )
}
