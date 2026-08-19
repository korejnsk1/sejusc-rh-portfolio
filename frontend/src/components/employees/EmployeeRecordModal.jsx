import { useCallback, useEffect, useState } from "react"
import { toast } from "sonner"
import { Loader2, Plus, Trash2 } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { Tabs } from "../ui/Tabs"
import { useAuth } from "../../context/AuthContext"
import { funcionariosApi } from "../../lib/funcionariosApi"
import { setoresApi } from "../../lib/setoresApi"
import { documentTemplatesApi } from "../../lib/documentTemplatesApi"
import { DocumentsSection } from "../documents/DocumentsSection"
import { GerarDocumentoSection } from "../documents/GerarDocumentoSection"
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
  { value: "documentos", label: "Documentos" },
  { value: "gerar_documento", label: "Gerar Documento" },
]

export function EmployeeRecordModal({ funcionario, onClose, onChanged }) {
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"

  const [tab, setTab] = useState("dados")
  const [loading, setLoading] = useState(false)
  const [current, setCurrent] = useState(funcionario)
  const [beneficiarios, setBeneficiarios] = useState([])
  const [ferias, setFerias] = useState([])
  const [transferencias, setTransferencias] = useState([])
  const [setores, setSetores] = useState([])
  const [templates, setTemplates] = useState([])

  const load = useCallback(async () => {
    if (!funcionario) return
    setLoading(true)
    try {
      const [b, f, t, s, tpl] = await Promise.all([
        funcionariosApi.beneficiarios.list(funcionario.id),
        funcionariosApi.ferias.list(funcionario.id),
        funcionariosApi.transferencias.list(funcionario.id),
        setoresApi.list(true),
        documentTemplatesApi.list(),
      ])
      setBeneficiarios(b ?? [])
      setFerias(f ?? [])
      setTransferencias(t ?? [])
      setSetores(s ?? [])
      setTemplates(tpl ?? [])
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar a ficha completa.")
    } finally {
      setLoading(false)
    }
  }, [funcionario])

  useEffect(() => {
    if (funcionario) {
      setTab("dados")
      setCurrent(funcionario)
      load()
    }
  }, [funcionario, load])

  // Uma transferência muda o setor atual de verdade (ver API.md) — o
  // `funcionario` recebido por prop é só o snapshot de quando a ficha foi
  // aberta, então recarrega o registro pra cabeçalho (nome/lotação/status)
  // não ficar mostrando a lotação antiga depois de transferir.
  async function refreshCurrent() {
    try {
      const fresh = await funcionariosApi.get(funcionario.id)
      setCurrent(fresh)
    } catch {
      // se falhar, mantém o snapshot anterior — não é crítico o bastante
      // pra interromper o fluxo (os dados da transferência já foram salvos).
    }
  }

  return (
    <Modal open={Boolean(funcionario)} onClose={onClose} title="Ficha do Funcionário" size="xl">
      {current && (
        <div className="flex flex-col gap-4">
          <div>
            <p className="mb-1 text-base font-bold text-[var(--color-text-h)]">{current.nome}</p>
            <p className="text-xs text-[var(--color-text-muted)]">
              {current.cargo || "Sem cargo"} · {current.secretaria_lotacao || "Sem lotação"} ·{" "}
              {STATUS_LABELS[current.status] ?? current.status}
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
                    <Row label="Matrícula" value={current.matricula} />
                    <Row label="CPF" value={current.cpf} />
                    <Row label="Vínculo" value={current.vinculo} />
                    <Row label="Função" value={current.funcao} />
                    <Row label="Data de admissão" value={fmtDate(current.data_admissao)} />
                    <Row label="Horário" value={current.horario_entrada && `${current.horario_entrada} — ${current.horario_saida}`} />
                    <Row label="Carga horária" value={current.carga_horaria} />
                  </div>
                  <div>
                    <Row label="RG" value={current.rg} />
                    <Row label="Órgão emissor" value={current.orgao_emissor} />
                    <Row label="PIS" value={current.pis} />
                    <Row label="Título de eleitor" value={current.titulo_eleitor} />
                    <Row label="Telefone" value={current.telefone} />
                    <Row label="Endereço" value={current.endereco} />
                    <Row label="Contato de emergência" value={current.contato_emergencia} />
                    <Row label="Data de nascimento" value={fmtDate(current.data_nascimento)} />
                    <Row label="Sexo" value={current.sexo} />
                    <Row label="Estado civil" value={current.estado_civil} />
                    <Row label="Nome do pai" value={current.nome_pai} />
                    <Row label="Nome da mãe" value={current.nome_mae} />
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
                    {
                      key: "para_setor_id",
                      placeholder: "Novo setor",
                      type: "select",
                      required: true,
                      options: setores.map((s) => ({ value: s.id, label: s.nome })),
                    },
                  ]}
                  onAdd={async (values) => {
                    await funcionariosApi.transferencias.create(funcionario.id, {
                      ...values,
                      para_setor_id: Number(values.para_setor_id),
                    })
                    await Promise.all([load(), refreshCurrent()])
                    onChanged?.()
                  }}
                  onRemove={async (id) => {
                    await funcionariosApi.transferencias.remove(funcionario.id, id)
                    await load()
                    onChanged?.()
                  }}
                />
              )}

              {tab === "documentos" && <DocumentsSection ownerId={current.id} ownerType="funcionario" canWrite={canWrite} />}

              {tab === "gerar_documento" && (
                <GerarDocumentoSection templates={templates} tipoPessoa="funcionario" pessoaId={current.id} />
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
    if (requiredField && !String(values[requiredField.key]).trim()) {
      toast.error(`Preencha "${requiredField.placeholder}".`)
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
