import { Modal } from "../ui/Modal"
import { useAuth } from "../../context/AuthContext"
import { AVATAR_CHIP, FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, STATUS_BADGE, STATUS_BADGE_SUCCESS, STATUS_BADGE_WARNING } from "../../styles/uiClasses"

const ROLE_LABELS = {
  admin: "Administrador",
  rh: "RH",
  secretaria: "Secretaria (somente leitura)",
}

function fmtDate(iso) {
  if (!iso) return "—"
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? "—" : d.toLocaleString("pt-BR")
}

function ReadOnlyField({ label, value }) {
  return (
    <label className={FIELD_LABEL}>
      <span>{label}</span>
      <div className={FIELD_WRAP}>
        <input type="text" readOnly value={value ?? "—"} className={FIELD_INPUT} />
      </div>
    </label>
  )
}

export function MyProfileModal({ open, onClose }) {
  const { user } = useAuth()

  const initials = (user?.name ?? "")
    .split(" ")
    .map((part) => part[0])
    .slice(0, 2)
    .join("")
    .toUpperCase()

  return (
    <Modal open={open} onClose={onClose} title="Meus dados">
      {user && (
        <div className="flex flex-col gap-4">
          <div className="flex items-center gap-3">
            <span className={`h-12 w-12 text-base ${AVATAR_CHIP}`}>{initials}</span>
            <div className="flex min-w-0 flex-col">
              <span className="truncate text-sm font-bold text-[var(--color-text-h)]">{user.name}</span>
              <span className={`${STATUS_BADGE} mt-1 w-fit ${user.ativo ? STATUS_BADGE_SUCCESS : STATUS_BADGE_WARNING}`}>
                {user.ativo ? "Conta ativa" : "Conta inativa"}
              </span>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <ReadOnlyField label="Matrícula" value={user.matricula} />
            <ReadOnlyField label="CPF" value={user.cpf} />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <ReadOnlyField label="Papel" value={ROLE_LABELS[user.role] ?? user.role} />
            <ReadOnlyField label="Cargo" value={user.cargo} />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <ReadOnlyField label="Termo de uso" value={user.termoAceito ? "Aceito" : "Pendente"} />
            <ReadOnlyField label="Conta criada em" value={fmtDate(user.createdAt)} />
          </div>

          <p className="text-xs text-[var(--color-text-muted)]">
            Nome, cargo e papel só podem ser alterados por um administrador. Para trocar sua senha, use "Redefinir
            senha" no menu da conta.
          </p>
        </div>
      )}
    </Modal>
  )
}
