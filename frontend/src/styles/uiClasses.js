export const ICON_BUTTON =
  "flex h-[38px] w-[38px] items-center justify-center rounded-xl text-[var(--color-text)] transition-all duration-150 hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)] active:scale-90"

export const FIELD_LABEL = "flex flex-col gap-1.5 text-[13px] font-semibold text-[var(--color-text-h)]"

// has-[:read-only] neutraliza o realce de foco (borda/anel) quando o
// input de dentro é somente-leitura — campo bloqueado não deve reagir
// visualmente a clique/foco, só campo editável reage.
export const FIELD_WRAP =
  "flex items-center gap-2 rounded-2xl border border-[var(--color-border)] bg-[var(--color-surface-alt)] px-3.5 transition-all duration-150 focus-within:border-sky-600 focus-within:bg-[var(--color-surface)] focus-within:ring-4 focus-within:ring-sky-500/10 dark:focus-within:border-sky-400 dark:focus-within:ring-sky-400/10 has-[:read-only]:focus-within:!border-[var(--color-border)] has-[:read-only]:focus-within:!bg-[var(--color-surface-alt)] has-[:read-only]:focus-within:!ring-0"

// cursor-default (não "not-allowed"): somente-leitura não é a mesma coisa
// que desabilitado — o campo ainda pode ser selecionado/copiado, só não
// editado, então o cursor de "bloqueado" seria enganoso.
export const FIELD_INPUT =
  "min-w-0 flex-1 border-0 bg-transparent py-3 font-sans text-sm text-[var(--color-text-h)] outline-none read-only:cursor-default read-only:text-[var(--color-text-muted)]"

export const FIELD_TOGGLE = "flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-[var(--color-text-muted)]"

export const PLACEHOLDER_TEXT = "text-sm leading-relaxed text-[var(--color-text)]"

export const STATUS_BADGE = "inline-flex flex-shrink-0 items-center rounded-full px-2.5 py-[3px] text-[11px] font-bold"
export const STATUS_BADGE_SUCCESS = "bg-emerald-500/10 text-emerald-600 dark:bg-emerald-400/15 dark:text-emerald-400"
export const STATUS_BADGE_WARNING = "bg-amber-500/10 text-amber-600 dark:bg-amber-400/15 dark:text-amber-400"
export const STATUS_BADGE_DANGER = "bg-rose-500/10 text-rose-600 dark:bg-rose-400/15 dark:text-rose-400"
export const STATUS_BADGE_INFO = "bg-blue-500/10 text-blue-600 dark:bg-blue-400/15 dark:text-blue-400"
export const STATUS_BADGE_SECONDARY = "bg-sky-800/10 text-sky-800 dark:bg-sky-400/15 dark:text-sky-400"

export const AVATAR_CHIP =
  "flex flex-shrink-0 items-center justify-center rounded-full bg-sky-800/10 font-heading font-bold text-sky-800 dark:bg-sky-400/15 dark:text-sky-400"
