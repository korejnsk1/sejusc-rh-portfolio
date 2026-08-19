import { useState } from "react"
import { toast } from "sonner"
import { FileDown, Loader2 } from "lucide-react"
import { Button } from "../ui/Button"
import { documentTemplatesApi } from "../../lib/documentTemplatesApi"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../../styles/uiClasses"

// Aba "Gerar Documento" da ficha de funcionário/estagiário — escolhe um
// template (.docx com placeholders) já cadastrado em
// /administracao/templates e baixa o documento preenchido com os dados
// desta pessoa. Reaproveitada pelos dois modais (EmployeeRecordModal e
// InternRecordModal) — só muda `tipoPessoa`/`pessoaId`.
export function GerarDocumentoSection({ templates, tipoPessoa, pessoaId }) {
  const [templateId, setTemplateId] = useState("")
  const [gerando, setGerando] = useState(false)

  async function handleGerar() {
    if (!templateId) {
      toast.error("Escolha um template.")
      return
    }
    setGerando(true)
    try {
      await documentTemplatesApi.gerar(templateId, { tipoPessoa, pessoaId })
      toast.success("Documento gerado com sucesso.")
    } catch (error) {
      toast.error(error.message || "Não foi possível gerar o documento.")
    } finally {
      setGerando(false)
    }
  }

  if (templates.length === 0) {
    return (
      <p className={PLACEHOLDER_TEXT}>
        Nenhum template cadastrado ainda — um administrador pode cadastrar em Administração &gt; Templates de
        Documento.
      </p>
    )
  }

  return (
    <div className="flex flex-col gap-4">
      <p className={PLACEHOLDER_TEXT}>
        Escolha um modelo pra gerar uma declaração, atestado ou ofício já preenchido com os dados desta pessoa.
      </p>
      <div className="flex flex-wrap items-end gap-3">
        <label className={`min-w-[220px] flex-1 ${FIELD_LABEL}`}>
          <span>Template</span>
          <div className={FIELD_WRAP}>
            <select value={templateId} onChange={(event) => setTemplateId(event.target.value)} className={FIELD_INPUT}>
              <option value="">Selecione...</option>
              {templates.map((template) => (
                <option key={template.id} value={template.id}>
                  {template.nome}
                </option>
              ))}
            </select>
          </div>
        </label>
        <Button variant="primary" icon={gerando ? Loader2 : FileDown} onClick={handleGerar} disabled={gerando}>
          {gerando ? "Gerando..." : "Gerar e baixar"}
        </Button>
      </div>
    </div>
  )
}
