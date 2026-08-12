export function Card({ title, description, actions, children, className }) {
  return (
    <section
      className={[
        "flex h-full flex-col rounded-2xl border border-[var(--color-border-light)] bg-[var(--color-surface)] p-5 shadow-[0_10px_30px_-18px_rgba(2,32,71,0.35)] sm:p-6",
        className,
      ]
        .filter(Boolean)
        .join(" ")}
    >
      {(title || actions) && (
        <div className="mb-4 flex flex-shrink-0 items-start justify-between gap-4">
          <div>
            {title && (
              <h2 className="mb-1 font-heading text-base font-bold text-[var(--color-text-h)]">{title}</h2>
            )}
            {description && <p className="text-sm text-[var(--color-text)]">{description}</p>}
          </div>
          {actions && <div className="flex flex-shrink-0 items-center gap-2">{actions}</div>}
        </div>
      )}
      <div className="min-h-0 flex-1">{children}</div>
    </section>
  )
}
