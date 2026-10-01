import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { Switch } from "../ui/Switch"
import { estagiariosApi } from "../../lib/estagiariosApi"
import { setoresApi } from "../../lib/setoresApi"
import { maskCPF, onlyDigits } from "../../lib/masks"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT } from "../../styles/uiClasses"

// Estagiário não tem ENUM de status no banco (coluna é VARCHAR livre, ver
// migration) — só os dois valores que o próprio backend de fato atribui
// (SoftDelete/Restore, ver estagiario_repository.go) fazem sentido aqui.
const STATUS_OPTIONS = [
  { value: "ativo", label: "Ativo" },
  { value: "desligado", label: "Desligado" },
]

const initialState = {
  nome: "",
  cargo: "",
  setor_id: "",
  curso: "",
  periodo_ano: "",
  turno_modalidade: "",
  horario_entrada: "",
  horario_saida: "",
  status: "ativo",
  ra: "",
  cpf: "",
  nome_emergencia: "",
  parentesco_emergencia: "",
  contato_emergencia: "",
  banco: "",
  agencia: "",
  conta_corrente: "",
  valor_bolsa: "",
  auxilio_transporte: "",
  etnia_raca: "",
  tipo_sanguineo: "",
  estado_civil: "",
  tipo_deficiencia: "",
  data_inicio_curso: "",
  data_fim_curso: "",
  inicio_contrato: "",
  final_contrato: "",
  data_inicio_estagio: "",
  data_fim_estagio: "",
}
const initialBooleans = { pcd: false, laudo_medico: false }

function toFormState(estagiario) {
  const next = { ...initialState }
  for (const key of Object.keys(initialState)) {
    if (estagiario[key] != null) next[key] = String(estagiario[key])
  }
  return next
}

function toPayload(form, booleans) {
  const payload = {}
  for (const [key, value] of Object.entries(form)) {
    if (key === "setor_id") continue
    payload[key] = value.trim() === "" ? null : value.trim()
  }
  payload.nome = form.nome.trim()
  payload.status = form.status
  payload.setor_id = form.setor_id === "" ? null : Number(form.setor_id)
  payload.pcd = booleans.pcd
  payload.laudo_medico = booleans.laudo_medico
  return payload
}

export function InternFormModal({ open, onClose, estagiario, onSuccess }) {
  const [form, setForm] = useState(initialState)
  const [booleans, setBooleans] = useState(initialBooleans)
  const [loading, setLoading] = useState(false)
  const [setores, setSetores] = useState([])

  const isEdit = Boolean(estagiario)

  useEffect(() => {
    if (!open) return
    setForm(estagiario ? toFormState(estagiario) : initialState)
    setBooleans(estagiario ? { pcd: Boolean(estagiario.pcd), laudo_medico: Boolean(estagiario.laudo_medico) } : initialBooleans)
  }, [open, estagiario])

  useEffect(() => {
    if (!open) return
    setoresApi
      .list()
      .then((data) => setSetores(data ?? []))
      .catch((error) => toast.error(error.message || "Não foi possível carregar os setores."))
  }, [open])

  function handleClose() {
    setForm(initialState)
    setBooleans(initialBooleans)
    onClose()
  }

  function update(field) {
    return (event) => setForm((f) => ({ ...f, [field]: event.target.value }))
  }

  async function handleSubmit(event) {
    event.preventDefault()

    if (!form.nome.trim()) {
      toast.error("Informe o nome completo.")
      return
    }
    if (form.cpf && onlyDigits(form.cpf).length !== 11) {
      toast.error("CPF inválido — informe os 11 dígitos ou deixe em branco.")
      return
    }

    setLoading(true)
    try {
      const payload = toPayload(form, booleans)
      if (isEdit) {
        await estagiariosApi.update(estagiario.id, payload)
        toast.success(`${form.nome.trim()} atualizado(a) com sucesso.`)
      } else {
        await estagiariosApi.create(payload)
        toast.success(`${form.nome.trim()} cadastrado(a) com sucesso.`)
      }
      onSuccess?.()
      handleClose()
    } catch (error) {
      toast.error(error.message || "Não foi possível salvar o estagiário.")
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal open={open} onClose={handleClose} title={isEdit ? "Atualizar estagiário" : "Novo estagiário"} size="xl">
      <form className="flex flex-col gap-5" onSubmit={handleSubmit}>
        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Identificação
          </legend>
          <label className={FIELD_LABEL}>
            <span>Nome completo</span>
            <div className={FIELD_WRAP}>
              <input type="text" placeholder="Nome do estagiário" value={form.nome} onChange={update("nome")} className={FIELD_INPUT} />
            </div>
          </label>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>CPF</span>
              <div className={FIELD_WRAP}>
                <input
                  type="text"
                  inputMode="numeric"
                  placeholder="000.000.000-00"
                  value={form.cpf}
                  onChange={(event) => setForm((f) => ({ ...f, cpf: maskCPF(event.target.value) }))}
                  className={FIELD_INPUT}
                />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>RA (registro acadêmico)</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.ra} onChange={update("ra")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Lotação e status
          </legend>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Cargo / função</span>
              <div className={FIELD_WRAP}>
                <input type="text" placeholder="Opcional" value={form.cargo} onChange={update("cargo")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Status</span>
              <div className={FIELD_WRAP}>
                <select value={form.status} onChange={update("status")} className={FIELD_INPUT}>
                  {STATUS_OPTIONS.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
              </div>
            </label>
          </div>
          <label className={FIELD_LABEL}>
            <span>Secretaria / Lotação</span>
            <div className={FIELD_WRAP}>
              <select value={form.setor_id} onChange={update("setor_id")} className={FIELD_INPUT}>
                <option value="">Sem lotação</option>
                {setores.map((setor) => (
                  <option key={setor.id} value={setor.id}>
                    {setor.ativo ? setor.nome : `${setor.nome} (inativo)`}
                  </option>
                ))}
              </select>
            </div>
          </label>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Entrada</span>
              <div className={FIELD_WRAP}>
                <input type="time" value={form.horario_entrada} onChange={update("horario_entrada")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Saída</span>
              <div className={FIELD_WRAP}>
                <input type="time" value={form.horario_saida} onChange={update("horario_saida")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Curso e estágio
          </legend>
          <div className="grid grid-cols-3 gap-3">
            <label className={FIELD_LABEL}>
              <span>Curso</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.curso} onChange={update("curso")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Período / ano</span>
              <div className={FIELD_WRAP}>
                <input type="text" placeholder="Ex.: 5º período" value={form.periodo_ano} onChange={update("periodo_ano")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Turno / modalidade</span>
              <div className={FIELD_WRAP}>
                <input type="text" placeholder="Ex.: Matutino" value={form.turno_modalidade} onChange={update("turno_modalidade")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Início do curso</span>
              <div className={FIELD_WRAP}>
                <input type="date" value={form.data_inicio_curso} onChange={update("data_inicio_curso")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Fim do curso</span>
              <div className={FIELD_WRAP}>
                <input type="date" value={form.data_fim_curso} onChange={update("data_fim_curso")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Início do contrato</span>
              <div className={FIELD_WRAP}>
                <input type="date" value={form.inicio_contrato} onChange={update("inicio_contrato")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Final do contrato</span>
              <div className={FIELD_WRAP}>
                <input type="date" value={form.final_contrato} onChange={update("final_contrato")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Início do estágio</span>
              <div className={FIELD_WRAP}>
                <input type="date" value={form.data_inicio_estagio} onChange={update("data_inicio_estagio")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Fim do estágio</span>
              <div className={FIELD_WRAP}>
                <input type="date" value={form.data_fim_estagio} onChange={update("data_fim_estagio")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Dados bancários e bolsa
          </legend>
          <div className="grid grid-cols-3 gap-3">
            <label className={FIELD_LABEL}>
              <span>Banco</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.banco} onChange={update("banco")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Agência</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.agencia} onChange={update("agencia")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Conta corrente</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.conta_corrente} onChange={update("conta_corrente")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Valor da bolsa</span>
              <div className={FIELD_WRAP}>
                <input type="text" placeholder="Ex.: 800.00" value={form.valor_bolsa} onChange={update("valor_bolsa")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Auxílio transporte</span>
              <div className={FIELD_WRAP}>
                <input type="text" placeholder="Ex.: 176.00" value={form.auxilio_transporte} onChange={update("auxilio_transporte")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Contato de emergência
          </legend>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Nome</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.nome_emergencia} onChange={update("nome_emergencia")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Parentesco</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.parentesco_emergencia} onChange={update("parentesco_emergencia")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <label className={FIELD_LABEL}>
            <span>Contato</span>
            <div className={FIELD_WRAP}>
              <input type="text" value={form.contato_emergencia} onChange={update("contato_emergencia")} className={FIELD_INPUT} />
            </div>
          </label>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Dados pessoais
          </legend>
          <div className="grid grid-cols-3 gap-3">
            <label className={FIELD_LABEL}>
              <span>Etnia / raça</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.etnia_raca} onChange={update("etnia_raca")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Tipo sanguíneo</span>
              <div className={FIELD_WRAP}>
                <input type="text" placeholder="Ex.: O+" value={form.tipo_sanguineo} onChange={update("tipo_sanguineo")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Estado civil</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.estado_civil} onChange={update("estado_civil")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <div className="flex flex-wrap items-center gap-6 pt-1">
            <Switch checked={booleans.pcd} onChange={(checked) => setBooleans((b) => ({ ...b, pcd: checked }))} label="PCD" />
            <Switch
              checked={booleans.laudo_medico}
              onChange={(checked) => setBooleans((b) => ({ ...b, laudo_medico: checked }))}
              label="Laudo médico entregue"
            />
          </div>
          {booleans.pcd && (
            <label className={FIELD_LABEL}>
              <span>Tipo de deficiência</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.tipo_deficiencia} onChange={update("tipo_deficiencia")} className={FIELD_INPUT} />
              </div>
            </label>
          )}
        </fieldset>

        <div className="mt-1 flex justify-end gap-2">
          <Button type="button" variant="ghost" onClick={handleClose} disabled={loading}>
            Cancelar
          </Button>
          <Button type="submit" variant="primary" disabled={loading}>
            {loading ? "Salvando..." : isEdit ? "Salvar alterações" : "Cadastrar"}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
