import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Modal } from "../ui/Modal"
import { Tabs } from "../ui/Tabs"
import { useAuth } from "../../context/AuthContext"
import { documentTemplatesApi } from "../../lib/documentTemplatesApi"
import { DocumentsSection } from "../documents/DocumentsSection"
import { GerarDocumentoSection } from "../documents/GerarDocumentoSection"

const STATUS_LABELS = { ativo: "Ativo", desligado: "Desligado" }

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
  { value: "documentos", label: "Documentos" },
  { value: "gerar_documento", label: "Gerar Documento" },
]

export function InternRecordModal({ estagiario, onClose }) {
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"
  const [tab, setTab] = useState("dados")
  const [templates, setTemplates] = useState([])

  useEffect(() => {
    if (estagiario) {
      setTab("dados")
      documentTemplatesApi
        .list()
        .then((data) => setTemplates(data ?? []))
        .catch((error) => toast.error(error.message || "Não foi possível carregar os templates."))
    }
  }, [estagiario])

  return (
    <Modal open={Boolean(estagiario)} onClose={onClose} title="Ficha do Estagiário" size="xl">
      {estagiario && (
        <div className="flex flex-col gap-4">
          <div>
            <p className="mb-1 text-base font-bold text-[var(--color-text-h)]">{estagiario.nome}</p>
            <p className="text-xs text-[var(--color-text-muted)]">
              {estagiario.cargo || "Sem cargo"} · {estagiario.secretaria_lotacao || "Sem lotação"} ·{" "}
              {STATUS_LABELS[estagiario.status] ?? estagiario.status}
            </p>
          </div>

          <Tabs tabs={TABS} active={tab} onChange={setTab} />

          <div className="h-[420px] overflow-y-auto pr-1">
            {tab === "dados" && (
              <div className="grid grid-cols-2 gap-x-6">
                <div>
                  <Row label="CPF" value={estagiario.cpf} />
                  <Row label="RA" value={estagiario.ra} />
                  <Row label="Curso" value={estagiario.curso} />
                  <Row label="Período / ano" value={estagiario.periodo_ano} />
                  <Row label="Turno / modalidade" value={estagiario.turno_modalidade} />
                  <Row label="Início do curso" value={fmtDate(estagiario.data_inicio_curso)} />
                  <Row label="Fim do curso" value={fmtDate(estagiario.data_fim_curso)} />
                  <Row label="Início do contrato" value={fmtDate(estagiario.inicio_contrato)} />
                  <Row label="Final do contrato" value={fmtDate(estagiario.final_contrato)} />
                  <Row label="Início do estágio" value={fmtDate(estagiario.data_inicio_estagio)} />
                  <Row label="Fim do estágio" value={fmtDate(estagiario.data_fim_estagio)} />
                </div>
                <div>
                  <Row label="Banco" value={estagiario.banco} />
                  <Row label="Agência" value={estagiario.agencia} />
                  <Row label="Conta corrente" value={estagiario.conta_corrente} />
                  <Row label="Valor da bolsa" value={estagiario.valor_bolsa} />
                  <Row label="Auxílio transporte" value={estagiario.auxilio_transporte} />
                  <Row label="Contato de emergência" value={estagiario.contato_emergencia} />
                  <Row label="Nome (emergência)" value={estagiario.nome_emergencia} />
                  <Row label="Parentesco (emergência)" value={estagiario.parentesco_emergencia} />
                  <Row label="Etnia / raça" value={estagiario.etnia_raca} />
                  <Row label="Tipo sanguíneo" value={estagiario.tipo_sanguineo} />
                  <Row label="Estado civil" value={estagiario.estado_civil} />
                  <Row label="PCD" value={estagiario.pcd ? "Sim" : null} />
                  <Row label="Tipo de deficiência" value={estagiario.tipo_deficiencia} />
                  <Row label="Laudo médico" value={estagiario.laudo_medico ? "Entregue" : null} />
                </div>
              </div>
            )}

            {tab === "documentos" && <DocumentsSection ownerId={estagiario.id} ownerType="estagiario" canWrite={canWrite} />}

            {tab === "gerar_documento" && (
              <GerarDocumentoSection templates={templates} tipoPessoa="estagiario" pessoaId={estagiario.id} />
            )}
          </div>
        </div>
      )}
    </Modal>
  )
}
