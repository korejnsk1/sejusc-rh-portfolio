import { useEffect, useMemo, useState } from "react"
import { toast } from "sonner"
import { FileDown } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { RadioGroup } from "../components/ui/RadioGroup"
import { Checkbox } from "../components/ui/Checkbox"
import { useEmployees } from "../context/EmployeesContext"
import { useSectors } from "../context/SectorsContext"
import { useHistory } from "../context/HistoryContext"
import { useAuth } from "../context/AuthContext"
import { EMPLOYMENT_TYPE_OPTIONS } from "../lib/employmentTypes"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../styles/uiClasses"

const VINCULO_OPTIONS = [{ value: "all", label: "Todos" }, ...EMPLOYMENT_TYPE_OPTIONS]

const GERAR_POR_OPTIONS = [
  { value: "setores", label: "Setores" },
  { value: "servidores", label: "Servidores" },
]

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

const CURRENT_YEAR = new Date().getFullYear()
const YEAR_OPTIONS = [CURRENT_YEAR - 1, CURRENT_YEAR, CURRENT_YEAR + 1]

export function Frequencia() {
  const { employees } = useEmployees()
  const { sectors } = useSectors()
  const { logEvent } = useHistory()
  const { user } = useAuth()

  const now = new Date()
  const [year, setYear] = useState(now.getFullYear())
  const [month, setMonth] = useState(now.getMonth() + 1)
  const [vinculo, setVinculo] = useState("all")
  const [gerarPor, setGerarPor] = useState("setores")
  const [selectedSectors, setSelectedSectors] = useState(new Set())
  const [selectedEmployees, setSelectedEmployees] = useState(new Set())

  const filteredEmployees = useMemo(
    () => employees.filter((employee) => vinculo === "all" || (employee.employmentType ?? "funcionario") === vinculo),
    [employees, vinculo]
  )

  const sectorRows = useMemo(
    () =>
      sectors.map((sector) => ({
        sector,
        count: filteredEmployees.filter((employee) => employee.department === sector).length,
      })),
    [sectors, filteredEmployees]
  )

  useEffect(() => {
    setSelectedEmployees(new Set())
  }, [vinculo])

  const allSectorsSelected = sectors.length > 0 && selectedSectors.size === sectors.length
  const allEmployeesSelected = filteredEmployees.length > 0 && selectedEmployees.size === filteredEmployees.length

  function toggleSector(sector) {
    setSelectedSectors((prev) => {
      const next = new Set(prev)
      if (next.has(sector)) next.delete(sector)
      else next.add(sector)
      return next
    })
  }

  function toggleAllSectors() {
    setSelectedSectors(allSectorsSelected ? new Set() : new Set(sectors))
  }

  function toggleEmployee(id) {
    setSelectedEmployees((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  function toggleAllEmployees() {
    setSelectedEmployees(allEmployeesSelected ? new Set() : new Set(filteredEmployees.map((employee) => employee.id)))
  }

  function handleGenerate() {
    const count = gerarPor === "setores" ? selectedSectors.size : selectedEmployees.size

    if (count === 0) {
      toast.error(`Selecione ao menos um ${gerarPor === "setores" ? "setor" : "servidor"} para gerar.`)
      return
    }

    const periodo = `${MONTHS[month - 1]}/${year}`
    const alvo = gerarPor === "setores" ? `${count} setor(es)` : `${count} servidor(es)`

    logEvent({
      type: "frequency",
      title: "Frequência gerada",
      description: `Folha de frequência de ${periodo} gerada para ${alvo}.`,
      actor: user?.name ?? "Sistema",
    })
    toast.success(`Frequência de ${periodo} gerada para ${alvo}.`)
  }

  const selectedCount = gerarPor === "setores" ? selectedSectors.size : selectedEmployees.size

  return (
    <div className="flex flex-col gap-6">
      <Card title="Frequência" description="Selecione o período e o público para gerar a folha de frequência.">
        <div className="flex flex-wrap items-end gap-x-6 gap-y-4">
          <div className="flex flex-col gap-1.5">
            <span className="text-xs font-semibold text-[var(--color-text-muted)]">Vínculo</span>
            <RadioGroup name="vinculo" options={VINCULO_OPTIONS} value={vinculo} onChange={setVinculo} />
          </div>

          <label className={`w-28 ${FIELD_LABEL}`}>
            <span>Ano</span>
            <div className={FIELD_WRAP}>
              <select value={year} onChange={(event) => setYear(Number(event.target.value))} className={FIELD_INPUT}>
                {YEAR_OPTIONS.map((y) => (
                  <option key={y} value={y}>
                    {y}
                  </option>
                ))}
              </select>
            </div>
          </label>

          <label className={`w-44 ${FIELD_LABEL}`}>
            <span>Mês</span>
            <div className={FIELD_WRAP}>
              <select value={month} onChange={(event) => setMonth(Number(event.target.value))} className={FIELD_INPUT}>
                {MONTHS.map((label, index) => (
                  <option key={label} value={index + 1}>
                    {label}
                  </option>
                ))}
              </select>
            </div>
          </label>

          <div className="flex flex-col gap-1.5">
            <span className="text-xs font-semibold text-[var(--color-text-muted)]">Gerar por</span>
            <RadioGroup name="gerar-por" options={GERAR_POR_OPTIONS} value={gerarPor} onChange={setGerarPor} />
          </div>
        </div>
      </Card>

      <Card
        title={gerarPor === "setores" ? "Setores" : "Servidores"}
        description={
          gerarPor === "setores"
            ? "Selecione os setores para os quais deseja gerar a frequência."
            : "Selecione os servidores para os quais deseja gerar a frequência."
        }
        actions={
          <div className="flex items-center gap-3">
            <span className="text-xs font-semibold text-[var(--color-text-muted)]">
              {selectedCount} selecionado{selectedCount === 1 ? "" : "s"}
            </span>
            <Button variant="primary" icon={FileDown} onClick={handleGenerate}>
              Gerar Frequência
            </Button>
          </div>
        }
      >
        {gerarPor === "setores" ? (
          sectors.length === 0 ? (
            <p className={PLACEHOLDER_TEXT}>Nenhum setor cadastrado ainda.</p>
          ) : (
            <div className="overflow-hidden rounded-xl border border-[var(--color-border-light)]">
              <div className="grid grid-cols-[40px_1fr_140px] items-center gap-3 bg-[var(--color-surface-alt)] px-4 py-2.5 text-xs font-semibold tracking-wide text-[var(--color-text-muted)] uppercase">
                <Checkbox checked={allSectorsSelected} onChange={toggleAllSectors} ariaLabel="Selecionar todos os setores" />
                <span>Lotação</span>
                <span>Funcionários</span>
              </div>
              {sectorRows.map(({ sector, count }) => (
                <div
                  key={sector}
                  className="grid grid-cols-[40px_1fr_140px] items-center gap-3 border-t border-[var(--color-border-light)] px-4 py-3 hover:bg-[var(--color-surface-alt)]"
                >
                  <Checkbox
                    checked={selectedSectors.has(sector)}
                    onChange={() => toggleSector(sector)}
                    ariaLabel={`Selecionar setor ${sector}`}
                  />
                  <span className="truncate text-sm font-semibold text-[var(--color-text-h)]">{sector}</span>
                  <span className="text-sm text-[var(--color-text)]">{count}</span>
                </div>
              ))}
            </div>
          )
        ) : filteredEmployees.length === 0 ? (
          <p className={PLACEHOLDER_TEXT}>Nenhum servidor encontrado para esse vínculo.</p>
        ) : (
          <div className="overflow-hidden rounded-xl border border-[var(--color-border-light)]">
            <div className="grid grid-cols-[40px_1.4fr_1fr_1fr] items-center gap-3 bg-[var(--color-surface-alt)] px-4 py-2.5 text-xs font-semibold tracking-wide text-[var(--color-text-muted)] uppercase">
              <Checkbox
                checked={allEmployeesSelected}
                onChange={toggleAllEmployees}
                ariaLabel="Selecionar todos os servidores"
              />
              <span>Nome</span>
              <span>Cargo</span>
              <span>Lotação</span>
            </div>
            {filteredEmployees.map((employee) => (
              <div
                key={employee.id}
                className="grid grid-cols-[40px_1.4fr_1fr_1fr] items-center gap-3 border-t border-[var(--color-border-light)] px-4 py-3 hover:bg-[var(--color-surface-alt)]"
              >
                <Checkbox
                  checked={selectedEmployees.has(employee.id)}
                  onChange={() => toggleEmployee(employee.id)}
                  ariaLabel={`Selecionar ${employee.name}`}
                />
                <span className="truncate text-sm font-semibold text-[var(--color-text-h)]">{employee.name}</span>
                <span className="truncate text-sm text-[var(--color-text)]">{employee.role}</span>
                <span className="truncate text-sm text-[var(--color-text)]">{employee.department}</span>
              </div>
            ))}
          </div>
        )}
      </Card>
    </div>
  )
}
