import { ChevronLeft, ChevronRight } from "lucide-react"

const WEEKDAYS = ["Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"]
const MONTHS = [
  "Janeiro",
  "Fevereiro",
  "Março",
  "Abril",
  "Maio",
  "Junho",
  "Julho",
  "Agosto",
  "Setembro",
  "Outubro",
  "Novembro",
  "Dezembro",
]

function toDateKey(year, month, day) {
  return `${year}-${String(month + 1).padStart(2, "0")}-${String(day).padStart(2, "0")}`
}

function normalizeMonth(year, month) {
  if (month < 0) return { year: year - 1, month: 11 }
  if (month > 11) return { year: year + 1, month: 0 }
  return { year, month }
}

function buildMonthGrid(year, month) {
  const startWeekday = new Date(year, month, 1).getDay()
  const daysInMonth = new Date(year, month + 1, 0).getDate()
  const daysInPrevMonth = new Date(year, month, 0).getDate()

  const cells = []

  for (let i = startWeekday - 1; i >= 0; i--) {
    cells.push({ day: daysInPrevMonth - i, inMonth: false, month: month - 1 })
  }
  for (let day = 1; day <= daysInMonth; day++) {
    cells.push({ day, inMonth: true, month })
  }
  let nextDay = 1
  while (cells.length % 7 !== 0) {
    cells.push({ day: nextDay++, inMonth: false, month: month + 1 })
  }

  return cells
}

function dayClasses({ inMonth, isToday, isSelected, holiday }) {
  return [
    "relative flex items-center justify-center rounded-xl text-sm font-medium text-[var(--color-text-h)] transition-all duration-150 max-md:aspect-square active:scale-90",
    !inMonth && "text-[var(--color-text-muted)] opacity-45",
    isToday && !isSelected && "font-bold text-sky-800 dark:text-sky-400",
    !isSelected && !holiday && "hover:bg-[var(--color-surface-hover)]",
    holiday && holiday.type === "feriado" && !isSelected && "bg-rose-500/10 hover:bg-rose-500/15",
    holiday && holiday.type === "facultativo" && !isSelected && "bg-amber-500/12 hover:bg-amber-500/20",
    isSelected && "bg-sky-800 text-white hover:bg-sky-900 dark:bg-sky-600 dark:hover:bg-sky-500",
  ]
    .filter(Boolean)
    .join(" ")
}

export function Calendar({ viewDate, onChangeViewDate, selectedDate, onSelectDate, holidays, className }) {
  const year = viewDate.getFullYear()
  const month = viewDate.getMonth()
  const cells = buildMonthGrid(year, month)

  const today = new Date()
  const todayKey = toDateKey(today.getFullYear(), today.getMonth(), today.getDate())

  return (
    <div className={["flex select-none flex-col", className].filter(Boolean).join(" ")}>
      <div className="mb-4 flex flex-shrink-0 items-center justify-between">
        <button
          type="button"
          className="flex h-[34px] w-[34px] items-center justify-center rounded-xl text-[var(--color-text)] transition-all duration-150 hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)] active:scale-90"
          onClick={() => onChangeViewDate(new Date(year, month - 1, 1))}
          aria-label="Mês anterior"
        >
          <ChevronLeft size={18} />
        </button>
        <span className="font-heading text-base font-bold text-[var(--color-text-h)] capitalize">
          {MONTHS[month]} {year}
        </span>
        <button
          type="button"
          className="flex h-[34px] w-[34px] items-center justify-center rounded-xl text-[var(--color-text)] transition-all duration-150 hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)] active:scale-90"
          onClick={() => onChangeViewDate(new Date(year, month + 1, 1))}
          aria-label="Próximo mês"
        >
          <ChevronRight size={18} />
        </button>
      </div>

      <div className="mb-1 grid flex-shrink-0 grid-cols-7">
        {WEEKDAYS.map((day) => (
          <span
            key={day}
            className="py-2 text-center text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase"
          >
            {day}
          </span>
        ))}
      </div>

      <div className="grid min-h-0 flex-1 grid-cols-7 [grid-auto-rows:1fr] gap-1.5">
        {cells.map((cell, index) => {
          const { year: cellYear, month: cellMonth } = normalizeMonth(year, cell.month)
          const dateKey = toDateKey(cellYear, cellMonth, cell.day)
          const holiday = holidays[dateKey]
          const isToday = dateKey === todayKey
          const isSelected = dateKey === selectedDate

          return (
            <button
              type="button"
              key={`${dateKey}-${index}`}
              className={dayClasses({ inMonth: cell.inMonth, isToday, isSelected, holiday })}
              onClick={() => onSelectDate(dateKey)}
            >
              <span>{cell.day}</span>
              {holiday && (
                <span
                  className={`absolute bottom-1.5 left-1/2 h-[5px] w-[5px] -translate-x-1/2 rounded-full ${
                    isSelected ? "bg-white" : holiday.type === "facultativo" ? "bg-amber-500" : "bg-rose-500"
                  }`}
                />
              )}
            </button>
          )
        })}
      </div>
    </div>
  )
}
