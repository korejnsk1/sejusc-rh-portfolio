import { useState } from "react"
import { toast } from "sonner"
import { Loader2, Plus, Trash2 } from "lucide-react"
import { Button } from "./Button"
import { FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../../styles/uiClasses"

// Lista de sub-recurso genérica (dependentes/férias/transferências de
// funcionário, férias de estagiário, ...): mostra os itens já cadastrados
// com botão de remover, e um formulário inline pra adicionar um novo, cujos
// campos são descritos por `fields`.
export function SubList({ items, canWrite, emptyText, renderItem, fields, onAdd, onRemove }) {
  const emptyValues = Object.fromEntries(fields.map((f) => [f.key, ""]))
  const [values, setValues] = useState(emptyValues)
  const [submitting, setSubmitting] = useState(false)
  const [removingId, setRemovingId] = useState(null)

  async function handleAdd(event) {
    event.preventDefault()
    const missingField = fields.find((f) => f.required && !String(values[f.key]).trim())
    if (missingField) {
      toast.error(`Preencha "${missingField.placeholder}".`)
      return
    }
    setSubmitting(true)
    try {
      const payload = {}
      for (const f of fields) payload[f.key] = String(values[f.key]).trim() || undefined
      await onAdd(payload)
      setValues(emptyValues)
      toast.success("Registro adicionado.")
    } catch (error) {
      toast.error(error.message || "Não foi possível adicionar.")
    } finally {
      setSubmitting(false)
    }
  }

  async function handleRemove(id) {
    setRemovingId(id)
    try {
      await onRemove(id)
      toast.success("Registro removido.")
    } catch (error) {
      toast.error(error.message || "Não foi possível remover.")
    } finally {
      setRemovingId(null)
    }
  }

  return (
    <div className="flex flex-col gap-3">
      {items.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>{emptyText}</p>
      ) : (
        <div className="flex flex-col gap-1">
          {items.map((item) => (
            <div
              key={item.id}
              className="flex items-center justify-between gap-3 rounded-xl px-2 py-2 text-[13px] hover:bg-[var(--color-surface-alt)]"
            >
              <span className="min-w-0 flex-1 truncate text-[var(--color-text)]">{renderItem(item)}</span>
              {canWrite && (
                <button
                  type="button"
                  className="flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-[var(--color-text-muted)] transition-colors hover:text-rose-500"
                  onClick={() => handleRemove(item.id)}
                  disabled={removingId === item.id}
                  aria-label="Remover"
                >
                  {removingId === item.id ? <Loader2 size={15} className="animate-spin" /> : <Trash2 size={15} />}
                </button>
              )}
            </div>
          ))}
        </div>
      )}

      {canWrite && (
        <form onSubmit={handleAdd} className="flex flex-wrap items-end gap-2 border-t border-[var(--color-border-light)] pt-3">
          {fields.map((f) => (
            <div key={f.key} className={`min-w-[140px] flex-1 ${FIELD_WRAP}`}>
              {f.type === "select" ? (
                <select
                  value={values[f.key]}
                  onChange={(event) => setValues((v) => ({ ...v, [f.key]: event.target.value }))}
                  className={FIELD_INPUT}
                >
                  <option value="">{f.placeholder}</option>
                  {f.options.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
              ) : (
                <input
                  type={f.type}
                  placeholder={f.placeholder}
                  value={values[f.key]}
                  onChange={(event) => setValues((v) => ({ ...v, [f.key]: event.target.value }))}
                  className={FIELD_INPUT}
                />
              )}
            </div>
          ))}
          <Button type="submit" variant="secondary" icon={Plus} disabled={submitting} className="flex-shrink-0">
            {submitting ? "Adicionando..." : "Adicionar"}
          </Button>
        </form>
      )}
    </div>
  )
}
