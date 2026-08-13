import { useState } from "react"
import { toast } from "sonner"
import { Pencil, Trash2 } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { Calendar } from "../components/calendar/Calendar"
import { useHolidays } from "../context/HolidaysContext"
import { useHistory } from "../context/HistoryContext"
import { useAuth } from "../context/AuthContext"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../styles/uiClasses"

const TYPE_OPTIONS = [
  { value: "feriado", label: "Feriado" },
  { value: "facultativo", label: "Ponto Facultativo" },
]

const TYPE_LABELS = {
  feriado: "Feriado",
  facultativo: "Ponto Facultativo",
}

function todayKey() {
  const now = new Date()
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, "0")}-${String(now.getDate()).padStart(2, "0")}`
}

function formatDisplayDate(dateKey) {
  const [year, month, day] = dateKey.split("-").map(Number)
  return new Date(year, month - 1, day).toLocaleDateString("pt-BR", {
    day: "2-digit",
    month: "long",
    year: "numeric",
  })
}

export function Calendario() {
  const { holidays, upsertHoliday, removeHoliday } = useHolidays()
  const { logEvent } = useHistory()
  const { user } = useAuth()

  const initialDate = todayKey()
  const [viewDate, setViewDate] = useState(() => new Date())
  const [selectedDate, setSelectedDate] = useState(initialDate)
  const [description, setDescription] = useState(holidays[initialDate]?.description ?? "")
  const [type, setType] = useState(holidays[initialDate]?.type ?? "feriado")

  const existingHoliday = holidays[selectedDate]
  const sortedHolidays = Object.entries(holidays).sort(([a], [b]) => a.localeCompare(b))

  function handleSelectDate(dateKey) {
    setSelectedDate(dateKey)
    const holiday = holidays[dateKey]
    setDescription(holiday?.description ?? "")
    setType(holiday?.type ?? "feriado")

    const [year, month] = dateKey.split("-").map(Number)
    setViewDate(new Date(year, month - 1, 1))
  }

  function handleDateInputChange(event) {
    if (event.target.value) handleSelectDate(event.target.value)
  }

  function handleSave(event) {
    event.preventDefault()

    if (!description.trim()) {
      toast.error("Informe a descrição do feriado.")
      return
    }

    upsertHoliday(selectedDate, {
      description: description.trim(),
      type,
      createdBy: existingHoliday?.createdBy ?? user?.name ?? "Sistema",
    })
    logEvent({
      type: "holiday",
      title: existingHoliday ? "Feriado atualizado" : "Feriado cadastrado",
      description: `${description.trim()} em ${formatDisplayDate(selectedDate)}.`,
      actor: user?.name ?? "Sistema",
    })
    toast.success("Feriado salvo com sucesso.")
  }

  function handleRemoveDate(dateKey) {
    removeHoliday(dateKey)
    logEvent({
      type: "holiday",
      title: "Feriado removido",
      description: `Registro de ${formatDisplayDate(dateKey)} foi removido.`,
      actor: user?.name ?? "Sistema",
    })

    if (dateKey === selectedDate) {
      setDescription("")
      setType("feriado")
    }

    toast.success("Feriado removido.")
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="grid grid-cols-1 items-stretch gap-6 lg:grid-cols-2">
        <Card fill title="Feriado" description="Selecione uma data no calendário para editar.">
          <form className="flex h-full flex-col gap-4" onSubmit={handleSave}>
            <label className={FIELD_LABEL}>
              <span>Data do feriado</span>
              <div className={FIELD_WRAP}>
                <input type="date" value={selectedDate} onChange={handleDateInputChange} className={FIELD_INPUT} />
              </div>
            </label>

            <label className={FIELD_LABEL}>
              <span>Descrição do feriado</span>
              <div className={FIELD_WRAP}>
                <input
                  type="text"
                  placeholder="Ex: Confraternização Universal"
                  value={description}
                  onChange={(event) => setDescription(event.target.value)}
                  className={FIELD_INPUT}
                />
              </div>
            </label>

            <label className={FIELD_LABEL}>
              <span>Tipo</span>
              <div className={FIELD_WRAP}>
                <select value={type} onChange={(event) => setType(event.target.value)} className={FIELD_INPUT}>
                  {TYPE_OPTIONS.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
              </div>
            </label>

            <label className={FIELD_LABEL}>
              <span>Estado</span>
              <div className={FIELD_WRAP}>
                <input type="text" value="Rio de Janeiro (RJ)" readOnly className={FIELD_INPUT} />
              </div>
            </label>

            <div className="mt-auto flex justify-end gap-2 pt-1">
              {existingHoliday && (
                <Button type="button" variant="ghost" icon={Trash2} onClick={() => handleRemoveDate(selectedDate)}>
                  Remover
                </Button>
              )}
              <Button type="submit" variant="primary">
                Salvar feriado
              </Button>
            </div>
          </form>
        </Card>

        <Card fill title="Calendário" description="Feriados e pontos facultativos.">
          <div className="flex h-full flex-col">
            <Calendar
              className="min-h-0 flex-1"
              viewDate={viewDate}
              onChangeViewDate={setViewDate}
              selectedDate={selectedDate}
              onSelectDate={handleSelectDate}
              holidays={holidays}
            />
            <div className="mt-3 flex flex-shrink-0 gap-5 border-t border-[var(--color-border-light)] pt-3">
              <span className="flex items-center gap-2 text-xs text-[var(--color-text-muted)]">
                <span className="h-2.5 w-2.5 rounded-full bg-rose-500" /> Feriado
              </span>
              <span className="flex items-center gap-2 text-xs text-[var(--color-text-muted)]">
                <span className="h-2.5 w-2.5 rounded-full bg-amber-500" /> Ponto Facultativo
              </span>
            </div>
          </div>
        </Card>
      </div>

      <Card title="Feriados Cadastrados" description="Histórico de feriados e pontos facultativos registrados.">
        {sortedHolidays.length === 0 ? (
          <p className={PLACEHOLDER_TEXT}>Nenhum feriado cadastrado ainda.</p>
        ) : (
          <div className="flex flex-col gap-1">
            {sortedHolidays.map(([dateKey, holiday]) => (
              <div
                key={dateKey}
                className="flex items-center gap-4 border-b border-[var(--color-border-light)] py-3 last:border-b-0 max-sm:flex-wrap"
              >
                <span
                  className={`h-2 w-2 flex-shrink-0 rounded-full ${
                    holiday.type === "facultativo" ? "bg-amber-500" : "bg-rose-500"
                  }`}
                />
                <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="text-sm font-semibold text-[var(--color-text-h)]">{holiday.description}</span>
                  <span className="text-xs text-[var(--color-text-muted)]">
                    {formatDisplayDate(dateKey)} · {TYPE_LABELS[holiday.type] ?? holiday.type} · Cadastrado por{" "}
                    {holiday.createdBy ?? "Sistema"}
                  </span>
                </div>
                <div className="flex flex-shrink-0 gap-1 max-sm:w-full max-sm:justify-end">
                  <Button
                    variant="ghost"
                    icon={Pencil}
                    onClick={() => handleSelectDate(dateKey)}
                    aria-label={`Editar ${holiday.description}`}
                  >
                    Editar
                  </Button>
                  <Button
                    variant="ghost"
                    icon={Trash2}
                    onClick={() => handleRemoveDate(dateKey)}
                    aria-label={`Excluir ${holiday.description}`}
                  >
                    Excluir
                  </Button>
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>
    </div>
  )
}
