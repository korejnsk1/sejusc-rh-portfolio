import { Check } from "lucide-react"

export function Checkbox({ checked, onChange, ariaLabel }) {
  return (
    <label className="inline-flex cursor-pointer items-center">
      <input
        type="checkbox"
        checked={checked}
        onChange={(event) => onChange(event.target.checked)}
        aria-label={ariaLabel}
        className="peer sr-only"
      />
      <span className="flex h-5 w-5 flex-shrink-0 items-center justify-center rounded-md border-2 border-[var(--color-border)] bg-[var(--color-surface)] text-transparent transition-all duration-150 peer-checked:scale-105 peer-checked:border-sky-800 peer-checked:bg-sky-800 peer-checked:text-white peer-focus-visible:outline peer-focus-visible:outline-2 peer-focus-visible:outline-sky-500 peer-focus-visible:outline-offset-2">
        <Check size={14} strokeWidth={3} />
      </span>
    </label>
  )
}
