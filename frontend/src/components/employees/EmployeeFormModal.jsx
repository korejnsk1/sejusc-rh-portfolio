import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { Tabs } from "../ui/Tabs"
import { DocumentsSection } from "../documents/DocumentsSection"
import { funcionariosApi } from "../../lib/funcionariosApi"
import { setoresApi } from "../../lib/setoresApi"
import { maskCPF, maskPhone, onlyDigits } from "../../lib/masks"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../../styles/uiClasses"

const TABS = [
  { value: "informacoes", label: "Informações" },
  { value: "documentos", label: "Documentos" },
]

const STATUS_OPTIONS = [
  { value: "ativo", label: "Ativo" },
  { value: "ferias", label: "Férias" },
  { value: "afastado", label: "Afastado" },
  { value: "desligado", label: "Desligado" },
]

const VINCULO_OPTIONS = [
  { value: "Efetivo", label: "Efetivo" },
  { value: "Comissionado", label: "Comissionado" },
  { value: "Contratado", label: "Contratado" },
  { value: "Cedido", label: "Cedido" },
  { value: "Estagiário", label: "Estagiário" },
]

const SEXO_OPTIONS = [
  { value: "Masculino", label: "Masculino" },
  { value: "Feminino", label: "Feminino" },
]

const initialState = {
  nome: "",
  matricula: "",
  vinculo: "",
  cargo: "",
  funcao: "",
  setor_id: "",
  status: "ativo",
  horario_entrada: "08:00",
  horario_saida: "17:00",
  carga_horaria: "",
  cpf: "",
  rg: "",
  orgao_emissor: "",
  pis: "",
  titulo_eleitor: "",
  endereco: "",
  telefone: "",
  contato_emergencia: "",
  nome_pai: "",
  nome_mae: "",
  vencimento_salario: "",
  data_nascimento: "",
  sexo: "",
  estado_civil: "",
  data_admissao: "",
}

// Funcionario chega/sai da API com muitos campos *opcionais* como null —
// o form trabalha só com string (inputs controlados), então null vira "".
function toFormState(funcionario) {
  const next = { ...initialState }
  for (const key of Object.keys(initialState)) {
    if (funcionario[key] != null) next[key] = String(funcionario[key])
  }
  return next
}

// PUT é substituição completa — manda tudo de volta, convertendo "" para
// null nos campos opcionais (string vazia era só o estado do input).
// setor_id é a exceção: campo de escrita numérico (FK) — secretaria_lotacao
// não existe mais como campo de escrita, é só leitura (nome resolvido pelo
// backend via JOIN em setores).
function toPayload(form) {
  const payload = {}
  for (const [key, value] of Object.entries(form)) {
    if (key === "setor_id") continue
    payload[key] = value.trim() === "" ? null : value.trim()
  }
  payload.nome = form.nome.trim()
  payload.status = form.status
  payload.setor_id = form.setor_id === "" ? null : Number(form.setor_id)
  return payload
}

export function EmployeeFormModal({ open, onClose, funcionario, onSuccess }) {
  const [form, setForm] = useState(initialState)
  const [loading, setLoading] = useState(false)
  const [setores, setSetores] = useState([])
  const [tab, setTab] = useState("informacoes")
  // Preenchido quando um cadastro NOVO é salvo com sucesso: sem isso, a aba
  // Documentos ficaria bloqueada até fechar e reabrir a ficha em modo
  // edição, já que documentos exigem um funcionario_id que só existe depois
  // do INSERT. Com isso, o modal continua aberto após "Cadastrar" e deixa
  // anexar os documentos na hora, sem precisar reabrir.
  const [createdId, setCreatedId] = useState(null)

  const isEdit = Boolean(funcionario)
  const ownerId = funcionario?.id ?? createdId

  useEffect(() => {
    if (!open) return
    setForm(funcionario ? toFormState(funcionario) : initialState)
    setTab("informacoes")
    setCreatedId(null)
  }, [open, funcionario])

  useEffect(() => {
    if (!open) return
    // Lista TODOS os setores (não só ativos) — um funcionário já atribuído
    // a um setor desativado precisa continuar mostrando ele selecionado;
    // atribuir a um NOVO desativado é bloqueado pelo próprio backend (400).
    setoresApi
      .list()
      .then((data) => setSetores(data ?? []))
      .catch((error) => toast.error(error.message || "Não foi possível carregar os setores."))
  }, [open])

  function handleClose() {
    setForm(initialState)
    onClose()
  }

  function update(field) {
    return (event) => setForm((f) => ({ ...f, [field]: event.target.value }))
  }

  async function handleSubmit(event) {
    event.preventDefault()

    // Segunda submissão do mesmo cadastro (depois que "Cadastrar" já virou
    // "Concluir") — o funcionário já existe, só fecha o modal.
    if (createdId) {
      handleClose()
      return
    }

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
      const payload = toPayload(form)
      if (isEdit) {
        await funcionariosApi.update(funcionario.id, payload)
        toast.success(`${form.nome.trim()} atualizado(a) com sucesso.`)
        onSuccess?.()
        handleClose()
      } else {
        const data = await funcionariosApi.create(payload)
        toast.success(`${form.nome.trim()} cadastrado(a) com sucesso. Anexe os documentos abaixo, se quiser.`)
        onSuccess?.()
        setCreatedId(data?.id ?? null)
        setTab("documentos")
      }
    } catch (error) {
      toast.error(error.message || "Não foi possível salvar o funcionário.")
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal
      open={open}
      onClose={handleClose}
      title={isEdit ? "Atualizar funcionário" : createdId ? "Funcionário cadastrado" : "Novo funcionário"}
      size="xl"
    >
      <form className="flex flex-col gap-5" onSubmit={handleSubmit}>
        <Tabs tabs={TABS} active={tab} onChange={setTab} />

        <div className={tab === "informacoes" ? "flex flex-col gap-5" : "hidden"}>
        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Identificação
          </legend>
          <label className={FIELD_LABEL}>
            <span>Nome completo</span>
            <div className={FIELD_WRAP}>
              <input type="text" placeholder="Nome do funcionário" value={form.nome} onChange={update("nome")} className={FIELD_INPUT} />
            </div>
          </label>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Matrícula</span>
              <div className={FIELD_WRAP}>
                <input type="text" placeholder="Ex.: 1234" value={form.matricula} onChange={update("matricula")} className={FIELD_INPUT} />
              </div>
            </label>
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
          </div>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Vínculo e lotação
          </legend>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Vínculo</span>
              <div className={FIELD_WRAP}>
                <select value={form.vinculo} onChange={update("vinculo")} className={FIELD_INPUT}>
                  <option value="">Selecione</option>
                  {VINCULO_OPTIONS.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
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
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Cargo</span>
              <div className={FIELD_WRAP}>
                <input type="text" placeholder="Ex.: Analista de RH" value={form.cargo} onChange={update("cargo")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Função</span>
              <div className={FIELD_WRAP}>
                <input type="text" placeholder="Opcional" value={form.funcao} onChange={update("funcao")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <div className="grid grid-cols-2 gap-3">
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
            <label className={FIELD_LABEL}>
              <span>Data de admissão</span>
              <div className={FIELD_WRAP}>
                <input type="date" value={form.data_admissao} onChange={update("data_admissao")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Jornada (folha de frequência)
          </legend>
          <div className="grid grid-cols-3 gap-3">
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
            <label className={FIELD_LABEL}>
              <span>Carga horária</span>
              <div className={FIELD_WRAP}>
                <input
                  type="text"
                  placeholder="Ex.: 30h semanais"
                  value={form.carga_horaria}
                  onChange={update("carga_horaria")}
                  className={FIELD_INPUT}
                />
              </div>
            </label>
          </div>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Documentos de identificação
          </legend>
          <div className="grid grid-cols-3 gap-3">
            <label className={FIELD_LABEL}>
              <span>RG</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.rg} onChange={update("rg")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Órgão emissor</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.orgao_emissor} onChange={update("orgao_emissor")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>PIS</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.pis} onChange={update("pis")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <label className={FIELD_LABEL}>
            <span>Título de eleitor</span>
            <div className={FIELD_WRAP}>
              <input type="text" value={form.titulo_eleitor} onChange={update("titulo_eleitor")} className={FIELD_INPUT} />
            </div>
          </label>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Contato e endereço
          </legend>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Telefone</span>
              <div className={FIELD_WRAP}>
                <input
                  type="tel"
                  inputMode="numeric"
                  placeholder="(00) 00000-0000"
                  value={form.telefone}
                  onChange={(event) => setForm((f) => ({ ...f, telefone: maskPhone(event.target.value) }))}
                  className={FIELD_INPUT}
                />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Contato de emergência</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.contato_emergencia} onChange={update("contato_emergencia")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <label className={FIELD_LABEL}>
            <span>Endereço</span>
            <div className={FIELD_WRAP}>
              <input type="text" value={form.endereco} onChange={update("endereco")} className={FIELD_INPUT} />
            </div>
          </label>
        </fieldset>

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-1 text-xs font-bold tracking-wide text-[var(--color-text-muted)] uppercase">
            Dados pessoais
          </legend>
          <div className="grid grid-cols-3 gap-3">
            <label className={FIELD_LABEL}>
              <span>Data de nascimento</span>
              <div className={FIELD_WRAP}>
                <input type="date" value={form.data_nascimento} onChange={update("data_nascimento")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Sexo</span>
              <div className={FIELD_WRAP}>
                <select value={form.sexo} onChange={update("sexo")} className={FIELD_INPUT}>
                  <option value="">Selecione</option>
                  {SEXO_OPTIONS.map((option) => (
                    <option key={option.value} value={option.value}>
                      {option.label}
                    </option>
                  ))}
                </select>
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Estado civil</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.estado_civil} onChange={update("estado_civil")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <label className={FIELD_LABEL}>
              <span>Nome do pai</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.nome_pai} onChange={update("nome_pai")} className={FIELD_INPUT} />
              </div>
            </label>
            <label className={FIELD_LABEL}>
              <span>Nome da mãe</span>
              <div className={FIELD_WRAP}>
                <input type="text" value={form.nome_mae} onChange={update("nome_mae")} className={FIELD_INPUT} />
              </div>
            </label>
          </div>
          <label className={FIELD_LABEL}>
            <span>Vencimento (salário)</span>
            <div className={FIELD_WRAP}>
              <input
                type="text"
                placeholder="Ex.: 3500.00"
                value={form.vencimento_salario}
                onChange={update("vencimento_salario")}
                className={FIELD_INPUT}
              />
            </div>
          </label>
        </fieldset>
        </div>

        <div className={tab === "documentos" ? "" : "hidden"}>
          {ownerId ? (
            <DocumentsSection ownerId={ownerId} ownerType="funcionario" canWrite={true} />
          ) : (
            <p className={PLACEHOLDER_TEXT}>
              Salve o cadastro na aba "Informações" primeiro — os documentos só podem ser anexados depois que o
              funcionário existir.
            </p>
          )}
        </div>

        <div className="mt-1 flex justify-end gap-2">
          {!createdId && (
            <Button type="button" variant="ghost" onClick={handleClose} disabled={loading}>
              Cancelar
            </Button>
          )}
          <Button type="submit" variant="primary" disabled={loading}>
            {loading ? "Salvando..." : createdId ? "Concluir" : isEdit ? "Salvar alterações" : "Cadastrar"}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
