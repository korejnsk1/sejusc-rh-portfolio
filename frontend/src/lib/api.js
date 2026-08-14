// Base da API configurável via VITE_API_URL. Sem a env var: em dev aponta
// direto para o backend Go em localhost:8001 (CORS já libera :5173 pra
// isso — ver CORS_ALLOWED_ORIGINS no .env.example); em build de produção
// cai para caminho relativo, porque o nginx do frontend já faz proxy de
// /api/ para o container do backend no mesmo origin (ver frontend/nginx.conf).
const BASE_URL = import.meta.env.VITE_API_URL ?? (import.meta.env.DEV ? "http://localhost:8001" : "")

const ACCESS_TOKEN_KEY = "sejusc_access_token"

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

// Todas as respostas da API seguem o envelope { data } | { error } (ver
// pkg/response no backend) — request() desembrulha isso uma única vez,
// então quem consome `api` recebe o payload direto ou uma Error com a
// mensagem que o backend mandou.
async function request(path, options = {}) {
  const token = getAccessToken()

  const res = await fetch(`${BASE_URL}/api${path}`, {
    headers: {
      "Content-Type": "application/json",
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...options.headers,
    },
    ...options,
  })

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

// Monta querystring a partir de um objeto, pulando chaves undefined/null/"".
export function toQuery(params) {
  const usp = new URLSearchParams()
  for (const [key, value] of Object.entries(params ?? {})) {
    if (value !== undefined && value !== null && value !== "") usp.set(key, value)
  }
  const qs = usp.toString()
  return qs ? `?${qs}` : ""
}

// Baixa um arquivo binário (PDF/ZIP da frequência) — essas rotas não
// devolvem o envelope {data}/{error} no sucesso (respondem o arquivo cru
// com Content-Type application/pdf|zip), só no erro (aí sim é JSON), por
// isso não passam pelo request() genérico acima.
export async function downloadFile(path) {
  const token = getAccessToken()
  const res = await fetch(`${BASE_URL}/api${path}`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
  })

  if (!res.ok) {
    const isJson = res.headers.get("content-type")?.includes("application/json")
    const body = isJson ? await res.json().catch(() => null) : null
    throw new Error(body?.error || res.statusText || `Erro na requisição (${res.status})`)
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
