import { useCallback, useEffect, useState } from "react"
import { toast } from "sonner"
import { Loader2, Plus, Trash2 } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { Tabs } from "../ui/Tabs"
import { useAuth } from "../../context/AuthContext"
import { funcionariosApi } from "../../lib/funcionariosApi"
import { FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../../styles/uiClasses"

const STATUS_LABELS = { ativo: "Ativo", ferias: "Férias", afastado: "Afastado", desligado: "Desligado" }

function Row({ label, value }) {
  if (!value) return null
  return (
    <div className="flex items-baseline justify-between gap-4 border-b border-[var(--color-border-light)] py-2.5 text-[13px] last:border-b-0">
      <span className="flex-shrink-0 text-[var(--color-text-muted)]">{label}</span>
      <strong className="text-right font-semibold text-[var(--color-text-h)]">{value}</strong>
    </div>
  )
}

function fmtDate(value) {
  if (!value) return null
  const [y, m, d] = value.split("-")
  return y && m && d ? `${d}/${m}/${y}` : value
}

const TABS = [
  { value: "dados", label: "Dados" },
  { value: "dependentes", label: "Dependentes" },
  { value: "ferias", label: "Férias" },
  { value: "transferencias", label: "Transferências" },
]

export function EmployeeRecordModal({ funcionario, onClose, onChanged }) {
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"

  const [tab, setTab] = useState("dados")
  const [loading, setLoading] = useState(false)
  const [beneficiarios, setBeneficiarios] = useState([])
  const [ferias, setFerias] = useState([])
  const [transferencias, setTransferencias] = useState([])

  const load = useCallback(async () => {
    if (!funcionario) return
    setLoading(true)
    try {
      const [b, f, t] = await Promise.all([
        funcionariosApi.beneficiarios.list(funcionario.id),
        funcionariosApi.ferias.list(funcionario.id),
        funcionariosApi.transferencias.list(funcionario.id),
      ])
      setBeneficiarios(b ?? [])
      setFerias(f ?? [])
      setTransferencias(t ?? [])
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar a ficha completa.")
    } finally {
      setLoading(false)
    }
  }, [funcionario])

  useEffect(() => {
    if (funcionario) {
      setTab("dados")
      load()
    }
  }, [funcionario, load])

  return (
    <Modal open={Boolean(funcionario)} onClose={onClose} title="Ficha do Funcionário" size="xl">
      {funcionario && (
        <div className="flex flex-col gap-4">
          <div>
            <p className="mb-1 text-base font-bold text-[var(--color-text-h)]">{funcionario.nome}</p>
            <p className="text-xs text-[var(--color-text-muted)]">
              {funcionario.cargo || "Sem cargo"} · {funcionario.secretaria_lotacao || "Sem lotação"} ·{" "}
              {STATUS_LABELS[funcionario.status] ?? funcionario.status}
            </p>
          </div>

          <Tabs
            tabs={TABS.map((t) => ({
              ...t,
              count:
                t.value === "dependentes"
                  ? beneficiarios.length
                  : t.value === "ferias"
                    ? ferias.length
                    : t.value === "transferencias"
                      ? transferencias.length
                      : undefined,
            }))}
            active={tab}
            onChange={setTab}
          />

          <div className="h-[420px] overflow-y-auto pr-1">
          {loading ? (
            <div className="flex h-full items-center justify-center gap-2 text-[var(--color-text-muted)]">
              <Loader2 size={18} className="animate-spin" />
              Carregando...
            </div>
          ) : (
            <>
              {tab === "dados" && (
                <div className="grid grid-cols-2 gap-x-6">
                  <div>
                    <Row label="Matrícula" value={funcionario.matricula} />
                    <Row label="CPF" value={funcionario.cpf} />
                    <Row label="Vínculo" value={funcionario.vinculo} />
                    <Row label="Função" value={funcionario.funcao} />
                    <Row label="Data de admissão" value={fmtDate(funcionario.data_admissao)} />
                    <Row label="Horário" value={funcionario.horario_entrada && `${funcionario.horario_entrada} — ${funcionario.horario_saida}`} />
                    <Row label="Carga horária" value={funcionario.carga_horaria} />
                  </div>
                  <div>
                    <Row label="RG" value={funcionario.rg} />
                    <Row label="Órgão emissor" value={funcionario.orgao_emissor} />
                    <Row label="PIS" value={funcionario.pis} />
                    <Row label="Título de eleitor" value={funcionario.titulo_eleitor} />
                    <Row label="Telefone" value={funcionario.telefone} />
                    <Row label="Endereço" value={funcionario.endereco} />
                    <Row label="Contato de emergência" value={funcionario.contato_emergencia} />
                    <Row label="Data de nascimento" value={fmtDate(funcionario.data_nascimento)} />
                    <Row label="Sexo" value={funcionario.sexo} />
                    <Row label="Estado civil" value={funcionario.estado_civil} />
                    <Row label="Nome do pai" value={funcionario.nome_pai} />
                    <Row label="Nome da mãe" value={funcionario.nome_mae} />
                  </div>
                </div>
              )}

              {tab === "dependentes" && (
                <SubList
                  items={beneficiarios}
                  canWrite={canWrite}
                  emptyText="Nenhum dependente cadastrado."
                  renderItem={(item) => (
                    <>
                      <strong className="text-[var(--color-text-h)]">{item.nome}</strong>
                      {item.parentesco && ` · ${item.parentesco}`}
                      {item.data_nascimento && ` · ${fmtDate(item.data_nascimento)}`}
                    </>
                  )}
                  fields={[
                    { key: "nome", placeholder: "Nome do dependente", type: "text", required: true },
                    { key: "parentesco", placeholder: "Parentesco", type: "text" },
                    { key: "data_nascimento", placeholder: "Nascimento", type: "date" },
                  ]}
                  onAdd={async (values) => {
                    await funcionariosApi.beneficiarios.create(funcionario.id, values)
                    await load()
                    onChanged?.()
                  }}
                  onRemove={async (id) => {
                    await funcionariosApi.beneficiarios.remove(funcionario.id, id)
                    await load()
                    onChanged?.()
                  }}
                />
              )}

              {tab === "ferias" && (
                <SubList
                  items={ferias}
                  canWrite={canWrite}
                  emptyText="Nenhum período de férias registrado."
                  renderItem={(item) => (
                    <>
                      <strong className="text-[var(--color-text-h)]">{item.periodo_aquisicao || "—"}</strong>
                      {item.periodo_utilizacao && ` · gozo: ${item.periodo_utilizacao}`}
                    </>
                  )}
                  fields={[
                    { key: "periodo_aquisicao", placeholder: "Período aquisitivo (ex.: 2025-2026)", type: "text" },
                    { key: "periodo_utilizacao", placeholder: "Período de gozo (ex.: jan/2027)", type: "text" },
                  ]}
                  onAdd={async (values) => {
                    await funcionariosApi.ferias.create(funcionario.id, values)
                    await load()
                    onChanged?.()
                  }}
                  onRemove={async (id) => {
                    await funcionariosApi.ferias.remove(funcionario.id, id)
                    await load()
                    onChanged?.()
                  }}
                />
              )}

              {tab === "transferencias" && (
                <SubList
                  items={transferencias}
                  canWrite={canWrite}
                  emptyText="Nenhuma transferência registrada."
                  renderItem={(item) => (
                    <>
                      <strong className="text-[var(--color-text-h)]">{fmtDate(item.data_transferencia) || "—"}</strong>
                      {item.de_lotacao && ` · de ${item.de_lotacao}`}
                      {item.para_lotacao && ` para ${item.para_lotacao}`}
                    </>
                  )}
                  fields={[
                    { key: "data_transferencia", placeholder: "Data", type: "date" },
                    { key: "de_lotacao", placeholder: "De (lotação)", type: "text" },
                    { key: "para_lotacao", placeholder: "Para (lotação)", type: "text" },
                  ]}
                  onAdd={async (values) => {
                    await funcionariosApi.transferencias.create(funcionario.id, values)
                    await load()
                    onChanged?.()
                  }}
                  onRemove={async (id) => {
                    await funcionariosApi.transferencias.remove(funcionario.id, id)
                    await load()
                    onChanged?.()
                  }}
                />
              )}
            </>
          )}
          </div>
        </div>
      )}
    </Modal>
  )
}

function SubList({ items, canWrite, emptyText, renderItem, fields, onAdd, onRemove }) {
  const emptyValues = Object.fromEntries(fields.map((f) => [f.key, ""]))
  const [values, setValues] = useState(emptyValues)
  const [submitting, setSubmitting] = useState(false)
  const [removingId, setRemovingId] = useState(null)

  async function handleAdd(event) {
    event.preventDefault()
    const requiredField = fields.find((f) => f.required)
    if (requiredField && !values[requiredField.key].trim()) {
      toast.error(`Preencha "${requiredField.placeholder}".`)
      return
    }
    setSubmitting(true)
    try {
      const payload = {}
      for (const f of fields) payload[f.key] = values[f.key].trim() || undefined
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
              <input
                type={f.type}
                placeholder={f.placeholder}
                value={values[f.key]}
                onChange={(event) => setValues((v) => ({ ...v, [f.key]: event.target.value }))}
                className={FIELD_INPUT}
              />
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
