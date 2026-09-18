import { useCallback, useEffect, useState } from "react"
import { toast } from "sonner"
import { KeyRound, Loader2, Pencil, Plus, UserCheck, UserX } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Button } from "../../components/ui/Button"
import { AddUserModal } from "../../components/admin/AddUserModal"
import { EditUserRoleModal } from "../../components/admin/EditUserRoleModal"
import { ResetUserPasswordModal } from "../../components/admin/ResetUserPasswordModal"
import { ConfirmModal } from "../../components/ui/ConfirmModal"
import { useAuth } from "../../context/AuthContext"
import { usuariosApi } from "../../lib/usuariosApi"
import {
  STATUS_BADGE,
  STATUS_BADGE_SUCCESS,
  STATUS_BADGE_WARNING,
  AVATAR_CHIP,
  PLACEHOLDER_TEXT,
} from "../../styles/uiClasses"

const ROLE_LABELS = {
  admin: "Administrador",
  rh: "RH",
  secretaria: "Secretaria",
}

function initialsOf(name) {
  return (name || "")
    .split(" ")
    .map((part) => part[0])
    .slice(0, 2)
    .join("")
    .toUpperCase()
}

export function UsersManagement() {
  const { user } = useAuth()
  const isAdmin = user?.role === "admin"

  const [usuarios, setUsuarios] = useState([])
  const [loading, setLoading] = useState(true)
  const [togglingId, setTogglingId] = useState(null)

  const [addModalOpen, setAddModalOpen] = useState(false)
  const [editingUsuario, setEditingUsuario] = useState(null)
  const [resettingUsuario, setResettingUsuario] = useState(null)
  const [pendingToggleUsuario, setPendingToggleUsuario] = useState(null)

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

  const activeAdminCount = usuarios.filter((u) => u.role === "admin" && u.ativo).length

  async function confirmToggleActive() {
    const usuario = pendingToggleUsuario
    if (!usuario) return

    setTogglingId(usuario.id)
    try {
      // PUT /api/usuarios/{id} é substituição completa de {nome, cargo,
      // role, ativo} — manda os 4 de volta (ver API.md), mesmo só
      // alternando ativo aqui.
      await usuariosApi.updateRoleStatus(usuario.id, {
        nome: usuario.nome,
        cargo: usuario.cargo,
        role: usuario.role,
        ativo: !usuario.ativo,
      })
      toast.success(`${usuario.nome} ${usuario.ativo ? "desativado(a)" : "reativado(a)"} com sucesso.`)
      setPendingToggleUsuario(null)
      await fetchUsuarios()
    } catch (error) {
      toast.error(error.message || "Não foi possível atualizar o usuário.")
    } finally {
      setTogglingId(null)
    }
  }

  return (
    <>
      <Card
        title="Gerenciamento de Usuários"
        description="Contas com acesso ao sistema SEJUSC RH."
        actions={
          isAdmin ? (
            <Button variant="primary" icon={Plus} onClick={() => setAddModalOpen(true)}>
              Novo Usuário
            </Button>
          ) : null
        }
      >
        {loading ? (
          <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
            <Loader2 size={18} className="animate-spin" />
            Carregando usuários...
          </div>
        ) : usuarios.length === 0 ? (
          <p className={PLACEHOLDER_TEXT}>Nenhum usuário cadastrado ainda.</p>
        ) : (
          <div className="flex flex-col gap-1">
            {usuarios.map((usuario) => {
              const isSelf = usuario.id === user?.id
              const isLastActiveAdmin = usuario.role === "admin" && usuario.ativo && activeAdminCount <= 1
              const toggling = togglingId === usuario.id

              return (
                <div
                  key={usuario.id}
                  className={`flex items-center gap-3 rounded-xl px-2 py-2.5 transition-colors hover:bg-[var(--color-surface-alt)] max-sm:flex-wrap ${
                    usuario.ativo ? "" : "opacity-60"
                  }`}
                >
                  <span className={`h-9 w-9 text-[13px] ${AVATAR_CHIP}`}>{initialsOf(usuario.nome)}</span>
                  <div className="flex min-w-0 flex-1 flex-col leading-tight">
                    <span className="text-sm font-semibold text-[var(--color-text-h)]">
                      {usuario.nome}
                      {isSelf && <span className="ml-1.5 text-xs font-normal text-[var(--color-text-muted)]">(você)</span>}
                    </span>
                    <span className="truncate text-xs text-[var(--color-text-muted)]">
                      {ROLE_LABELS[usuario.role] ?? usuario.role}
                      {usuario.cargo ? ` · ${usuario.cargo}` : ""} · {usuario.matricula}
                    </span>
                  </div>
                  <span className={`${STATUS_BADGE} ${usuario.ativo ? STATUS_BADGE_SUCCESS : STATUS_BADGE_WARNING}`}>
                    {usuario.ativo ? "Ativo" : "Inativo"}
                  </span>
                  <div className="flex flex-shrink-0 gap-1 max-sm:w-full max-sm:justify-end">
                    <Button
                      variant="ghost"
                      icon={KeyRound}
                      onClick={() => setResettingUsuario(usuario)}
                      aria-label={`Redefinir senha de ${usuario.nome}`}
                    >
                      Redefinir senha
                    </Button>
                    <Button
                      variant="ghost"
                      icon={Pencil}
                      onClick={() => setEditingUsuario(usuario)}
                      disabled={isSelf}
                      title={isSelf ? "Use a tela de perfil para alterar a própria conta" : undefined}
                      aria-label={`Editar ${usuario.nome}`}
                    >
                      Editar
                    </Button>
                    <Button
                      variant="ghost"
                      icon={toggling ? Loader2 : usuario.ativo ? UserX : UserCheck}
                      onClick={() => setPendingToggleUsuario(usuario)}
                      disabled={isSelf || toggling || (usuario.ativo && isLastActiveAdmin)}
                      title={
                        isSelf
                          ? "Use a tela de perfil para alterar a própria conta"
                          : usuario.ativo && isLastActiveAdmin
                            ? "Não é possível desativar o último administrador ativo"
                            : undefined
                      }
                      aria-label={`${usuario.ativo ? "Desativar" : "Reativar"} ${usuario.nome}`}
                    >
                      {usuario.ativo ? "Desativar" : "Reativar"}
                    </Button>
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </Card>

      <AddUserModal open={addModalOpen} onClose={() => setAddModalOpen(false)} onSuccess={fetchUsuarios} />
      <EditUserRoleModal usuario={editingUsuario} onClose={() => setEditingUsuario(null)} onSuccess={fetchUsuarios} />
      <ResetUserPasswordModal
        usuario={resettingUsuario}
        onClose={() => setResettingUsuario(null)}
        onSuccess={fetchUsuarios}
      />
      <ConfirmModal
        open={Boolean(pendingToggleUsuario)}
        onClose={() => setPendingToggleUsuario(null)}
        onConfirm={confirmToggleActive}
        title={pendingToggleUsuario?.ativo ? "Desativar usuário" : "Reativar usuário"}
        description={
          <>
            Tem certeza que deseja {pendingToggleUsuario?.ativo ? "desativar" : "reativar"}{" "}
            <strong className="text-[var(--color-text-h)]">{pendingToggleUsuario?.nome}</strong>?
            {pendingToggleUsuario?.ativo
              ? " O usuário perderá acesso ao sistema até ser reativado."
              : " O usuário voltará a ter acesso ao sistema."}
          </>
        }
        confirmLabel={pendingToggleUsuario?.ativo ? "Desativar" : "Reativar"}
        variant={pendingToggleUsuario?.ativo ? "danger" : "primary"}
        loading={togglingId === pendingToggleUsuario?.id}
      />
    </>
  )
}
