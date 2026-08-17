import { useCallback, useEffect, useState } from "react"
import { toast } from "sonner"
import { KeyRound, Loader2, Search } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Button } from "../../components/ui/Button"
import { RadioGroup } from "../../components/ui/RadioGroup"
import { ResetUserPasswordModal } from "../../components/admin/ResetUserPasswordModal"
import { usuariosApi } from "../../lib/usuariosApi"
import { AVATAR_CHIP, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT, STATUS_BADGE, STATUS_BADGE_SUCCESS, STATUS_BADGE_WARNING } from "../../styles/uiClasses"

const ROLE_LABELS = { admin: "Administrador", rh: "RH", secretaria: "Secretaria" }
const ROLE_OPTIONS = [
  { value: "", label: "Todos" },
  { value: "admin", label: "Admin" },
  { value: "rh", label: "RH" },
  { value: "secretaria", label: "Secretaria" },
]

function initialsOf(name) {
  return (name || "")
    .split(" ")
    .map((part) => part[0])
    .slice(0, 2)
    .join("")
    .toUpperCase()
}

// Não existe, no backend, um fluxo de "solicitação" de redefinição vinda
// de um usuário não autenticado (ver router.go — só /auth/login e
// /auth/refresh são públicas). A única forma real de redefinir a senha de
// outra pessoa é o admin fazer isso diretamente via POST
// /usuarios/{id}/resetar-senha — exatamente o mesmo endpoint que
// UsersManagement.jsx já usa. Esta tela é um atalho focado só nisso: busca
// rápida de um usuário + redefinição, sem o resto da gestão de contas.
export function PasswordResets() {
  const [usuarios, setUsuarios] = useState([])
  const [loading, setLoading] = useState(true)
  const [search, setSearch] = useState("")
  const [roleFilter, setRoleFilter] = useState("")
  const [resettingUsuario, setResettingUsuario] = useState(null)

  const fetchUsuarios = useCallback(async () => {
    setLoading(true)
    try {
      const data = await usuariosApi.list()
      setUsuarios(data ?? [])
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar os usuários.")
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchUsuarios()
  }, [fetchUsuarios])

  const term = search.trim().toLowerCase()
  const filtered = usuarios.filter((usuario) => {
    if (roleFilter && usuario.role !== roleFilter) return false
    if (!term) return true
    return (
      usuario.nome?.toLowerCase().includes(term) ||
      usuario.matricula?.toLowerCase().includes(term) ||
      usuario.cargo?.toLowerCase().includes(term)
    )
  })

  return (
    <>
      <Card title="Redefinições de Senha" description="Busque um usuário e gere uma nova senha temporária para ele.">
        <div className="mb-4 flex flex-wrap items-center gap-3">
          <div className={`min-w-[220px] flex-1 ${FIELD_WRAP}`}>
            <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
            <input
              type="text"
              placeholder="Buscar por nome, matrícula ou cargo..."
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              className={FIELD_INPUT}
            />
          </div>
          <RadioGroup name="role-filter" options={ROLE_OPTIONS} value={roleFilter} onChange={setRoleFilter} />
        </div>

        {loading ? (
          <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
            <Loader2 size={18} className="animate-spin" />
            Carregando usuários...
          </div>
        ) : filtered.length === 0 ? (
          <p className={PLACEHOLDER_TEXT}>Nenhum usuário encontrado.</p>
        ) : (
          <div className="flex flex-col gap-1">
            {filtered.map((usuario) => (
              <div
                key={usuario.id}
                className={`flex items-center gap-3 rounded-xl px-2 py-2.5 transition-colors hover:bg-[var(--color-surface-alt)] max-sm:flex-wrap ${
                  usuario.ativo ? "" : "opacity-60"
                }`}
              >
                <span className={`h-9 w-9 text-[13px] ${AVATAR_CHIP}`}>{initialsOf(usuario.nome)}</span>
                <div className="flex min-w-0 flex-1 flex-col leading-tight">
                  <span className="text-sm font-semibold text-[var(--color-text-h)]">{usuario.nome}</span>
                  <span className="truncate text-xs text-[var(--color-text-muted)]">
                    {ROLE_LABELS[usuario.role] ?? usuario.role}
                    {usuario.cargo ? ` · ${usuario.cargo}` : ""} · {usuario.matricula}
                  </span>
                </div>
                <span className={`${STATUS_BADGE} ${usuario.ativo ? STATUS_BADGE_SUCCESS : STATUS_BADGE_WARNING}`}>
                  {usuario.ativo ? "Ativo" : "Inativo"}
                </span>
                <Button variant="secondary" icon={KeyRound} onClick={() => setResettingUsuario(usuario)} className="flex-shrink-0">
                  Redefinir senha
                </Button>
              </div>
            ))}
          </div>
        )}
      </Card>

      <ResetUserPasswordModal
        usuario={resettingUsuario}
        onClose={() => setResettingUsuario(null)}
        onSuccess={fetchUsuarios}
      />
    </>
  )
}
