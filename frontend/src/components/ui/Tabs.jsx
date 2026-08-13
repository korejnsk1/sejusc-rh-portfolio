export function Tabs({ tabs, active, onChange }) {
  return (
    <div role="tablist" className="flex gap-1 overflow-x-auto border-b border-[var(--color-border)]">
      {tabs.map((tab) => {
        const isActive = tab.value === active

        return (
          <button
            key={tab.value}
            type="button"
            role="tab"
            aria-selected={isActive}
            onClick={() => onChange(tab.value)}
            className={[
              "flex flex-shrink-0 items-center gap-2 border-b-2 px-4 py-2.5 text-sm font-semibold whitespace-nowrap transition-colors",
              isActive
                ? "border-sky-800 text-sky-800 dark:border-sky-400 dark:text-sky-400"
                : "border-transparent text-[var(--color-text-muted)] hover:border-[var(--color-border)] hover:text-[var(--color-text-h)]",
            ].join(" ")}
          >
            {tab.label}
            {tab.count !== undefined && (
              <span
                className={[
                  "inline-flex min-w-[20px] items-center justify-center rounded-full px-1.5 py-0.5 text-[11px] font-bold transition-colors",
                  isActive
                    ? "bg-sky-800 text-white dark:bg-sky-500"
                    : "bg-[var(--color-surface-alt)] text-[var(--color-text-muted)]",
                ].join(" ")}
              >
                {tab.count}
              </span>
            )}
          </button>
        )
      })}
    </div>
  )
}
