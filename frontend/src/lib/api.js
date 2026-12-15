// Base da API configurável via VITE_API_URL. Sem a env var: em dev aponta
// direto para o backend Go em localhost:8001 (CORS já libera :5173 pra
// isso — ver CORS_ALLOWED_ORIGINS no .env.example); em build de produção
// cai para caminho relativo, porque o nginx do frontend já faz proxy de
// /api/ para o container do backend no mesmo origin (ver frontend/nginx.conf).
const BASE_URL = import.meta.env.VITE_API_URL ?? (import.meta.env.DEV ? "http://localhost:8001" : "")

const ACCESS_TOKEN_KEY = "sejusc_access_token"
const REFRESH_TOKEN_KEY = "sejusc_refresh_token"

// Disparado quando o refresh token também já não vale mais (expirado,
// revogado por logout em outra aba, etc.) — a sessão realmente acabou.
// AuthContext escuta isso pra limpar o usuário e mandar pro /login; api.js
// não conhece React/rotas, só avisa que a sessão morreu.
export const SESSION_EXPIRED_EVENT = "sejusc:session-expired"

export function getAccessToken() {
  try {
    return localStorage.getItem(ACCESS_TOKEN_KEY)
  } catch {
    return null
  }
}

export function setAccessToken(token) {
  try {
    if (token) localStorage.setItem(ACCESS_TOKEN_KEY, token)
    else localStorage.removeItem(ACCESS_TOKEN_KEY)
  } catch {
    // ignore storage errors
  }
}

export function getRefreshToken() {
  try {
    return localStorage.getItem(REFRESH_TOKEN_KEY)
  } catch {
    return null
  }
}

export function setRefreshToken(token) {
  try {
    if (token) localStorage.setItem(REFRESH_TOKEN_KEY, token)
    else localStorage.removeItem(REFRESH_TOKEN_KEY)
  } catch {
    // ignore storage errors
  }
}

function clearTokens() {
  setAccessToken(null)
  setRefreshToken(null)
}

// Só uma renovação em voo por vez: se várias chamadas tomam 401 ao mesmo
// tempo (token expirou no meio de uma tela que dispara várias requisições
// juntas), todas esperam a MESMA renovação em vez de cada uma gastar o
// refresh token — o backend rotaciona o refresh token a cada uso (o
// antigo para de valer), então duas chamadas de refresh em paralelo com o
// mesmo token fariam a segunda falhar por engano.
let refreshPromise = null

async function refreshAccessToken() {
  const refreshToken = getRefreshToken()
  if (!refreshToken) return false

  try {
    const res = await fetch(`${BASE_URL}/api/auth/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refresh_token: refreshToken }),
    })
    if (!res.ok) return false

    const body = await res.json().catch(() => null)
    const tokens = body?.data
    if (!tokens?.access_token) return false

    setAccessToken(tokens.access_token)
    setRefreshToken(tokens.refresh_token)
    return true
  } catch {
    return false
  }
}

// Essas rotas nunca tentam se auto-renovar: login/refresh porque não faz
// sentido (senão vira loop), logout porque authApi.logout() já trata
// falha como best-effort — sem isso, um logout com token já expirado
// cairia em 401 → tenta refresh → refresh token também já foi limpo →
// dispara SESSION_EXPIRED_EVENT → AuthContext desloga de novo → chama
// logout() de novo → loop.
const NO_RETRY_PATHS = ["/auth/login", "/auth/refresh", "/auth/logout"]

// Todas as respostas da API seguem o envelope { data } | { error } (ver
// pkg/response no backend) — request() desembrulha isso uma única vez,
// então quem consome `api` recebe o payload direto ou uma Error com a
// mensagem que o backend mandou.
//
// `allowRetry` controla o retry automático em 401: true na chamada
// original, false na refeita após renovar o token (evita loop infinito se
// o 401 persistir por outro motivo).
async function request(path, options = {}, allowRetry = true) {
  const token = getAccessToken()

  const res = await fetch(`${BASE_URL}/api${path}`, {
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...options.headers,
    },
    ...options,
  })

  if (res.status === 401 && allowRetry && !NO_RETRY_PATHS.includes(path)) {
    if (!refreshPromise) {
      refreshPromise = refreshAccessToken().finally(() => {
        refreshPromise = null
      })
    }
    const refreshed = await refreshPromise
    if (refreshed) {
      return request(path, options, false)
    }
    // Refresh token também inválido/expirado — sessão acabou de verdade.
    clearTokens()
    window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT))
  }

  const isJson = res.headers.get("content-type")?.includes("application/json")
  const body = isJson ? await res.json().catch(() => null) : null

  if (!res.ok) {
    throw new Error(body?.error || res.statusText || `Erro na requisição (${res.status})`)
  }

  return body?.data ?? null
}

export const api = {
  get: (path) => request(path),
  post: (path, body) => request(path, { method: "POST", body: JSON.stringify(body) }),
  put: (path, body) => request(path, { method: "PUT", body: JSON.stringify(body) }),
  delete: (path) => request(path, { method: "DELETE" }),
}

// Upload multipart/form-data (anexo de documento) — não passa por request()
// porque não pode levar Content-Type: application/json; o browser define o
// Content-Type (com boundary) sozinho quando o body é um FormData, então
// aqui é só não sobrescrever isso. Mesmo envelope {data}/{error} e mesmo
// retry de 401 do request() genérico.
async function requestForm(path, formData, allowRetry = true) {
  const token = getAccessToken()

  const res = await fetch(`${BASE_URL}/api${path}`, {
    method: "POST",
    headers: token ? { Authorization: `Bearer ${token}` } : {},
    body: formData,
  })

  if (res.status === 401 && allowRetry) {
    if (!refreshPromise) {
      refreshPromise = refreshAccessToken().finally(() => {
        refreshPromise = null
      })
    }
    const refreshed = await refreshPromise
    if (refreshed) {
      return requestForm(path, formData, false)
    }
    clearTokens()
    window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT))
  }

  const isJson = res.headers.get("content-type")?.includes("application/json")
  const body = isJson ? await res.json().catch(() => null) : null

  if (!res.ok) {
    throw new Error(body?.error || res.statusText || `Erro na requisição (${res.status})`)
  }

  return body?.data ?? null
}

export const apiUpload = (path, formData) => requestForm(path, formData)

// Monta querystring a partir de um objeto, pulando chaves undefined/null/"".
export function toQuery(params) {
  const usp = new URLSearchParams()
  for (const [key, value] of Object.entries(params ?? {})) {
    if (value !== undefined && value !== null && value !== "") usp.set(key, value)
  }
  const qs = usp.toString()
  return qs ? `?${qs}` : ""
}

// Busca TODOS os registros ativos de uma listagem paginada (`recurso` =
// funcionariosApi ou estagiariosApi). O backend limita cada página a 200
// (pedir acima do teto cai pro padrão de 50, não pro teto), então busca
// página por página até completar o total.
export async function listarTodosAtivos(recurso) {
  const PAGINA = 200
  let offset = 0
  let todos = []
  for (;;) {
    const data = await recurso.list({ status: "ativo", limit: PAGINA, offset })
    const items = data?.items ?? []
    todos = todos.concat(items)
    const total = data?.total ?? todos.length
    if (items.length === 0 || todos.length >= total) break
    offset += PAGINA
  }
  return todos
}

// Baixa um arquivo binário (PDF/ZIP da frequência) — essas rotas não
// devolvem o envelope {data}/{error} no sucesso (respondem o arquivo cru
// com Content-Type application/pdf|zip), só no erro (aí sim é JSON), por
// isso não passam pelo request() genérico acima. Mesmo retry de 401 que
// request(), pelo mesmo motivo (token pode expirar no meio de uma sessão
// longa gerando/baixando frequência). `body` é opcional: se vier, vira um
// POST com JSON (lote de documentos, cuja lista de ids não cabe na URL).
export async function downloadFile(path, body, allowRetry = true) {
  const token = getAccessToken()
  const res = await fetch(`${BASE_URL}/api${path}`, {
    headers: {
      ...(body ? { "Content-Type": "application/json" } : {}),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    ...(body ? { method: "POST", body: JSON.stringify(body) } : {}),
  })

  if (res.status === 401 && allowRetry) {
    if (!refreshPromise) {
      refreshPromise = refreshAccessToken().finally(() => {
        refreshPromise = null
      })
    }
    const refreshed = await refreshPromise
    if (refreshed) {
      return downloadFile(path, body, false)
    }
    clearTokens()
    window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT))
  }

  if (!res.ok) {
    const isJson = res.headers.get("content-type")?.includes("application/json")
    const erro = isJson ? await res.json().catch(() => null) : null
    throw new Error(erro?.error || res.statusText || `Erro na requisição (${res.status})`)
  }

  const blob = await res.blob()
  const disposition = res.headers.get("content-disposition") || ""
  const match = disposition.match(/filename="?([^"]+)"?/)
  return { blob, filename: match?.[1] || "arquivo" }
}

// Dispara o download de um Blob no navegador (link temporário, sem tocar
// no DOM visível) — usado depois de downloadFile().
export function saveBlob(blob, filename) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement("a")
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}
