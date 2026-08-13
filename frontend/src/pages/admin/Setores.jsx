import { useMemo, useState } from "react"
import { toast } from "sonner"
import { Plus } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Button } from "../../components/ui/Button"
import { Tabs } from "../../components/ui/Tabs"
import { useSectors } from "../../context/SectorsContext"
import { useEmployees } from "../../context/EmployeesContext"
import { useHistory } from "../../context/HistoryContext"
import { useAuth } from "../../context/AuthContext"
import {
  FIELD_WRAP,
  FIELD_INPUT,
  PLACEHOLDER_TEXT,
  STATUS_BADGE,
  STATUS_BADGE_WARNING,
  AVATAR_CHIP,
} from "../../styles/uiClasses"

function initials(name) {
  return name
    .split(" ")
    .map((part) => part[0])
    .slice(0, 2)
    .join("")
    .toUpperCase()
}

export function Setores() {
  const { sectors, addSector } = useSectors()
  const { employees } = useEmployees()
  const { logEvent } = useHistory()
  const { user } = useAuth()

  const [newSector, setNewSector] = useState("")
  const [activeSector, setActiveSector] = useState(sectors[0] ?? "")

  const countsBySector = useMemo(() => {
    const map = {}
    for (const sector of sectors) {
      map[sector] = employees.filter((employee) => employee.department === sector).length
    }
    return map
  }, [sectors, employees])

  const employeesInActiveSector = useMemo(
    () => employees.filter((employee) => employee.department === activeSector),
    [employees, activeSector]
  )

  function handleAddSector(event) {
    event.preventDefault()
    const name = newSector.trim()

    if (!name) {
      toast.error("Informe o nome do setor.")
      return
    }
    if (sectors.some((sector) => sector.toLowerCase() === name.toLowerCase())) {
      toast.error("Esse setor já está cadastrado.")
      return
    }

    addSector(name)
    logEvent({
      type: "sector_added",
      title: "Setor cadastrado",
      description: `Setor ${name} foi cadastrado.`,
      actor: user?.name ?? "Sistema",
    })
    toast.success(`Setor ${name} cadastrado com sucesso.`)
    setNewSector("")
    setActiveSector(name)
  }

  const tabs = sectors.map((sector) => ({
    value: sector,
    label: sector,
    count: countsBySector[sector] ?? 0,
  }))

  return (
    <Card title="Gerenciamento de Setores" description="Cadastre e organize os setores da secretaria.">
      <form onSubmit={handleAddSector} className="mb-5 flex gap-2">
        <div className={`flex-1 ${FIELD_WRAP}`}>
          <input
            type="text"
            placeholder="Nome do novo setor (ex: SEDCA/UIP)"
            value={newSector}
            onChange={(event) => setNewSector(event.target.value)}
            className={FIELD_INPUT}
          />
        </div>
        <Button type="submit" variant="primary" icon={Plus} aria-label="Cadastrar setor">
          Adicionar
        </Button>
      </form>

      {sectors.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhum setor cadastrado ainda.</p>
      ) : (
        <>
          <Tabs tabs={tabs} active={activeSector} onChange={setActiveSector} />

          <div className="mt-4">
            <div className="mb-3 flex items-center justify-between">
              <h3 className="font-heading text-sm font-bold text-[var(--color-text-h)]">{activeSector}</h3>
              <span className="text-xs font-semibold text-[var(--color-text-muted)]">
                {employeesInActiveSector.length} usuário{employeesInActiveSector.length === 1 ? "" : "s"}
              </span>
            </div>

            {employeesInActiveSector.length === 0 ? (
              <p className={PLACEHOLDER_TEXT}>Nenhum usuário neste setor ainda.</p>
            ) : (
              <div className="flex flex-col gap-1">
                {employeesInActiveSector.map((employee) => {
                  const isActive = employee.active !== false

                  return (
                    <div
                      key={employee.id}
                      className="flex items-center gap-3 rounded-xl px-2 py-2.5 transition-colors hover:bg-[var(--color-surface-alt)]"
                    >
                      <span className={`h-9 w-9 text-[13px] ${AVATAR_CHIP}`}>{initials(employee.name)}</span>
                      <div className="flex min-w-0 flex-1 flex-col leading-tight">
                        <span className="text-sm font-semibold text-[var(--color-text-h)]">{employee.name}</span>
                        <span className="truncate text-xs text-[var(--color-text-muted)]">{employee.role}</span>
                      </div>
                      {!isActive && <span className={`${STATUS_BADGE} ${STATUS_BADGE_WARNING}`}>Inativo</span>}
                    </div>
                  )
                })}
              </div>
            )}
          </div>
        </>
      )}
    </Card>
  )
}
