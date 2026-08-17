import { KeyRound, LogIn, RotateCcw, Settings, ShieldCheck, UserCog, UserMinus, UserPlus } from "lucide-react"
import {
  STATUS_BADGE_SUCCESS,
  STATUS_BADGE_WARNING,
  STATUS_BADGE_DANGER,
  STATUS_BADGE_INFO,
  STATUS_BADGE_SECONDARY,
} from "../styles/uiClasses"

// Metadados de exibição pra cada `acao`/`entidade` que a auditoria do
// backend registra (ver internal/audit/audit.go — lista fechada de ações,
// entidade é texto livre mas usada de forma consistente pelos handlers).
// Compartilhado entre Auditoria.jsx (tabela completa) e Historico.jsx
// (timeline) pra não divergir a rotulagem entre as duas telas.
export const TONE_CLASSES = {
  success: STATUS_BADGE_SUCCESS,
  warning: STATUS_BADGE_WARNING,
  danger: STATUS_BADGE_DANGER,
  info: STATUS_BADGE_INFO,
  secondary: STATUS_BADGE_SECONDARY,
}

export const ACAO_META = {
  criar: { icon: UserPlus, tone: "success", label: "Criado" },
  atualizar: { icon: UserCog, tone: "warning", label: "Atualizado" },
  excluir: { icon: UserMinus, tone: "danger", label: "Excluído" },
  restaurar: { icon: RotateCcw, tone: "info", label: "Restaurado" },
  login: { icon: LogIn, tone: "info", label: "Login" },
  login_falhou: { icon: LogIn, tone: "danger", label: "Login falhou" },
  trocar_senha: { icon: KeyRound, tone: "warning", label: "Senha trocada" },
  resetar_senha: { icon: KeyRound, tone: "success", label: "Senha redefinida" },
  trocar_papel: { icon: ShieldCheck, tone: "secondary", label: "Papel alterado" },
}

export const ACAO_FALLBACK = { icon: Settings, tone: "secondary", label: null }

export const ENTIDADE_LABELS = {
  funcionario: "Funcionário",
  estagiario: "Estagiário",
  usuario: "Usuário",
  beneficiario: "Beneficiário",
  ferias: "Férias",
  transferencia: "Transferência",
  sessao: "Sessão",
  configuracao: "Configuração",
}

export function acaoMeta(acao) {
  const meta = ACAO_META[acao]
  if (meta) return meta
  return { ...ACAO_FALLBACK, label: acao }
}

export function entidadeLabel(entidade) {
  return ENTIDADE_LABELS[entidade] ?? entidade
}
