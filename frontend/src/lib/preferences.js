// Preferências de exibição puramente locais (por navegador) — mesmo
// padrão de tema/sidebar (ver ThemeContext e SIDEBAR_STORAGE_KEY em
// Sidebar.jsx). Diferente da URL do painel BI (ver configuracoesApi.js),
// isto não é institucional — cada pessoa decide se quer ver o card de
// aniversariantes no seu próprio Dashboard.
const SHOW_ANIVERSARIANTES_KEY = "sejusc_show_aniversariantes"

export function getShowAniversariantes() {
  try {
    const raw = localStorage.getItem(SHOW_ANIVERSARIANTES_KEY)
    return raw === null ? true : raw === "true"
  } catch {
    return true
  }
}

export function setShowAniversariantes(value) {
  try {
    localStorage.setItem(SHOW_ANIVERSARIANTES_KEY, String(value))
  } catch {
    // ignore storage errors
  }
}
