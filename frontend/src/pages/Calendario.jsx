import { useCallback, useEffect, useMemo, useState } from "react"
import { toast } from "sonner"
import { Loader2, Trash2 } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { Calendar } from "../components/calendar/Calendar"
import { useAuth } from "../context/AuthContext"
import { feriadosApi } from "../lib/feriadosApi"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../styles/uiClasses"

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
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"

  const initialDate = todayKey()
  const [viewDate, setViewDate] = useState(() => new Date())
  const [selectedDate, setSelectedDate] = useState(initialDate)
  const [description, setDescription] = useState("")
  const [pontoFacultativo, setPontoFacultativo] = useState(false)

  const [feriados, setFeriados] = useState([])
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [removingId, setRemovingId] = useState(null)

  const ano = viewDate.getFullYear()

  const fetchFeriados = useCallback(async () => {
    setLoading(true)
    try {
      const data = await feriadosApi.list(ano)
      setFeriados(data ?? [])
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar os feriados.")
    } finally {
      setLoading(false)
    }
  }, [ano])

  useEffect(() => {
    fetchFeriados()
  }, [fetchFeriados])

  const holidaysByDate = useMemo(() => {
    const map = {}
    for (const f of feriados) {
      map[f.data] = { type: f.ponto_facultativo ? "facultativo" : "feriado", description: f.descricao }
    }
    return map
  }, [feriados])

  const existingHoliday = feriados.find((f) => f.data === selectedDate)
  const sortedFeriados = [...feriados].sort((a, b) => a.data.localeCompare(b.data))

  function handleSelectDate(dateKey) {
    setSelectedDate(dateKey)
    setDescription("")
    setPontoFacultativo(false)

    const [year, month] = dateKey.split("-").map(Number)
    setViewDate(new Date(year, month - 1, 1))
  }

  function handleDateInputChange(event) {
    if (event.target.value) handleSelectDate(event.target.value)
  }

  async function handleSave(event) {
    event.preventDefault()

    if (!description.trim()) {
      toast.error("Informe a descrição do feriado.")
      return
    }

    setSaving(true)
    try {
      await feriadosApi.create({
        estado: "AM",
        data: selectedDate,
        descricao: description.trim(),
        ponto_facultativo: pontoFacultativo,
      })
      toast.success("Feriado salvo com sucesso.")
      setDescription("")
      setPontoFacultativo(false)
      await fetchFeriados()
    } catch (error) {
      toast.error(error.message || "Não foi possível salvar o feriado.")
    } finally {
      setSaving(false)
    }
  }

  async function handleRemove(feriado) {
    setRemovingId(feriado.id)
    try {
      await feriadosApi.remove(feriado.id)
      toast.success("Feriado removido.")
      await fetchFeriados()
    } catch (error) {
      toast.error(error.message || "Não foi possível remover o feriado.")
    } finally {
      setRemovingId(null)
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="grid grid-cols-1 items-stretch gap-6 lg:grid-cols-2">
        <Card fill title="Feriado" description="Selecione uma data no calendário.">
          {existingHoliday ? (
            <div className="flex h-full flex-col gap-4">
              <label className={FIELD_LABEL}>
                <span>Data</span>
                <div className={FIELD_WRAP}>
                  <input type="date" value={selectedDate} onChange={handleDateInputChange} className={FIELD_INPUT} />
                </div>
              </label>
              <label className={FIELD_LABEL}>
                <span>Descrição</span>
                <div className={FIELD_WRAP}>
                  <input type="text" readOnly value={existingHoliday.descricao} className={FIELD_INPUT} />
                </div>
              </label>
              <label className={FIELD_LABEL}>
                <span>Tipo</span>
                <div className={FIELD_WRAP}>
                  <input
                    type="text"
                    readOnly
                    value={existingHoliday.ponto_facultativo ? "Ponto Facultativo" : "Feriado"}
                    className={FIELD_INPUT}
                  />
                </div>
              </label>
              <p className="text-xs text-[var(--color-text-muted)]">
                Já existe um feriado cadastrado nessa data. Não é possível editar — remova e cadastre de novo se precisar
                mudar a descrição.
              </p>
              {canWrite && (
                <div className="mt-auto flex justify-end pt-1">
                  <Button
                    type="button"
                    variant="danger"
                    icon={removingId === existingHoliday.id ? Loader2 : Trash2}
                    disabled={removingId === existingHoliday.id}
                    onClick={() => handleRemove(existingHoliday)}
                  >
                    Remover
                  </Button>
                </div>
              )}
            </div>
          ) : canWrite ? (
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
                  <select
                    value={pontoFacultativo ? "facultativo" : "feriado"}
                    onChange={(event) => setPontoFacultativo(event.target.value === "facultativo")}
                    className={FIELD_INPUT}
                  >
                    <option value="feriado">Feriado</option>
                    <option value="facultativo">Ponto Facultativo</option>
                  </select>
                </div>
              </label>

              <label className={FIELD_LABEL}>
                <span>Estado</span>
                <div className={FIELD_WRAP}>
                  <input type="text" value="Amazonas (AM)" readOnly className={FIELD_INPUT} />
                </div>
              </label>

              <div className="mt-auto flex justify-end pt-1">
                <Button type="submit" variant="primary" disabled={saving}>
                  {saving ? "Salvando..." : "Salvar feriado"}
                </Button>
              </div>
            </form>
          ) : (
            <p className={PLACEHOLDER_TEXT}>Nenhum feriado cadastrado nessa data.</p>
          )}
        </Card>

        <Card fill title="Calendário" description="Feriados e pontos facultativos.">
          <div className="flex h-full flex-col">
            {loading ? (
              <div className="flex flex-1 items-center justify-center gap-2 text-[var(--color-text-muted)]">
                <Loader2 size={18} className="animate-spin" />
                Carregando...
              </div>
            ) : (
              <Calendar
                className="min-h-0 flex-1"
                viewDate={viewDate}
                onChangeViewDate={setViewDate}
                selectedDate={selectedDate}
                onSelectDate={handleSelectDate}
                holidays={holidaysByDate}
              />
            )}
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

      <Card title="Feriados Cadastrados" description={`Feriados e pontos facultativos registrados em ${ano}.`}>
        {sortedFeriados.length === 0 ? (
          <p className={PLACEHOLDER_TEXT}>Nenhum feriado cadastrado neste ano.</p>
        ) : (
          <div className="flex flex-col gap-1">
            {sortedFeriados.map((feriado) => (
              <div
                key={feriado.id}
                className="flex items-center gap-4 border-b border-[var(--color-border-light)] py-3 last:border-b-0 max-sm:flex-wrap"
              >
                <span
                  className={`h-2 w-2 flex-shrink-0 rounded-full ${
                    feriado.ponto_facultativo ? "bg-amber-500" : "bg-rose-500"
                  }`}
                />
                <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="text-sm font-semibold text-[var(--color-text-h)]">{feriado.descricao}</span>
                  <span className="text-xs text-[var(--color-text-muted)]">
                    {formatDisplayDate(feriado.data)} · {feriado.ponto_facultativo ? "Ponto Facultativo" : "Feriado"} ·{" "}
                    {feriado.estado}
                  </span>
                </div>
                {canWrite && (
                  <div className="flex flex-shrink-0 gap-1 max-sm:w-full max-sm:justify-end">
                    <Button
                      variant="ghost"
                      icon={removingId === feriado.id ? Loader2 : Trash2}
                      disabled={removingId === feriado.id}
                      onClick={() => handleRemove(feriado)}
                      aria-label={`Excluir ${feriado.descricao}`}
                    >
                      Excluir
                    </Button>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </Card>
    </div>
  )
}
