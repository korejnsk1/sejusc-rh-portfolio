export function RadioGroup({ name, options, value, onChange, className }) {
  return (
    <div
      role="radiogroup"
      className={[
        "inline-flex items-center gap-1 rounded-xl border border-[var(--color-border)] bg-[var(--color-surface)] p-1",
        className,
      ]
        .filter(Boolean)
        .join(" ")}
    >
      {options.map((option) => {
        const Icon = option.icon
        return (
          <label key={option.value} className="cursor-pointer">
            <input
              type="radio"
              name={name}
              value={option.value}
              checked={value === option.value}
              onChange={() => onChange(option.value)}
              className="peer sr-only"
            />
            <span className="flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-[13px] font-semibold text-[var(--color-text-muted)] transition-all duration-150 hover:text-[var(--color-text-h)] peer-checked:bg-sky-800 peer-checked:text-white peer-checked:hover:text-white peer-focus-visible:outline peer-focus-visible:outline-2 peer-focus-visible:outline-sky-500 peer-focus-visible:outline-offset-2 active:scale-95">
              {Icon && <Icon size={14} />}
              {option.label}
            </span>
          </label>
        )
      })}
    </div>
  )
}
