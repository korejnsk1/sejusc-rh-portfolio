import { useEffect, useState } from "react"
import { Outlet, useLocation } from "react-router-dom"
import { Sidebar } from "../components/layout/Sidebar"
import { Header } from "../components/layout/Header"
import { Footer } from "../components/layout/Footer"
import { CommandPalette } from "../components/search/CommandPalette"

const PAGE_TITLES = {
  "/": "Dashboard",
  "/frequencia": "Frequência",
  "/funcionarios": "Funcionários",
  "/estagiarios": "Estagiários",
  "/calendario": "Calendário",
  "/historico": "Histórico",
  "/administracao/usuarios": "Gerenciamento de Usuários",
  "/administracao/setores": "Setores",
  "/administracao/templates": "Templates de Documento",
  "/administracao/senhas": "Redefinições de Senha",
  "/administracao/auditoria": "Auditoria",
  "/administracao/configuracoes": "Configuração",
}

export function MainLayout() {
  const { pathname } = useLocation()
  const title = PAGE_TITLES[pathname] ?? "SEJUSC RH"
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

  // Trava html/body pra nunca rolarem (ver index.css) enquanto a área
  // logada estiver montada — só enquanto isso, porque /login e /equipe
  // ficam fora do MainLayout e precisam do scroll normal do documento.
  useEffect(() => {
    document.documentElement.classList.add("app-shell-active")
    document.body.classList.add("app-shell-active")
    return () => {
      document.documentElement.classList.remove("app-shell-active")
      document.body.classList.remove("app-shell-active")
    }
  }, [])

  return (
    <div className="flex h-svh w-full overflow-hidden bg-[var(--color-bg)]">
      <Sidebar />
      <div className="flex h-full min-h-0 min-w-0 flex-1 flex-col overflow-hidden">
        <Header title={title} onOpenSearch={() => setPaletteOpen(true)} />
        {/* min-h-0 é essencial aqui: sem ele, um flex item com overflow-y-auto
            não escolhe fazer rolagem interna — ele cresce pra caber todo o
            conteúdo (min-height:auto é o padrão em flex item), empurrando a
            página inteira e criando uma barra de rolagem "fantasma" no body,
            além da de dentro do <main>. Só ficava escondido em páginas
            curtas; Frequência (com tabela + várias seções empilhadas) expôs
            o bug.

            overscroll-contain evita um bug relacionado, só visível em
            páginas BEM longas (ex.: Frequência com a lista de servidores
            sem paginação, centenas de linhas): sem isso, quando o scroll
            do mouse chega no fim do <main>, o navegador ENCADEIA o scroll
            restante pro documento (<html>), que — por algum motivo ainda
            não totalmente claro (possível particularidade do Chromium com
            overflow-y-auto aninhado) — reporta um scrollHeight residual
            gigante. Isso arrasta a shell inteira do app (com h-svh +
            overflow-hidden) pra cima e pra fora da tela, expondo a área
            em branco abaixo — sensação de "scroll infinito" com um flash
            branco onde devia estar o fundo azul/escuro do app. contain
            trava o scroll dentro do <main> assim que ele chega no limite,
            sem nunca repassar pro documento. */}
        <main
          key={pathname}
          className="animate-fade-in min-h-0 flex-1 overflow-y-auto overscroll-contain p-6"
        >
          <Outlet />
        </main>
        <Footer />
      </div>
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} />
    </div>
  )
}
