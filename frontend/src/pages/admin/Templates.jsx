import { useCallback, useEffect, useRef, useState } from "react"
import { toast } from "sonner"
import { FileText, Loader2, Trash2, Upload } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Button } from "../../components/ui/Button"
import { useAuth } from "../../context/AuthContext"
import { documentTemplatesApi } from "../../lib/documentTemplatesApi"
import {
  FIELD_LABEL,
  FIELD_WRAP,
  FIELD_INPUT,
  PLACEHOLDER_TEXT,
  STATUS_BADGE,
  STATUS_BADGE_SECONDARY,
} from "../../styles/uiClasses"

const TIPO_OPTIONS = [
  { value: "declaracao", label: "Declaração" },
  { value: "atestado", label: "Atestado" },
  { value: "oficio", label: "Ofício" },
  { value: "outro", label: "Outro" },
]

const TIPO_LABEL = Object.fromEntries(TIPO_OPTIONS.map((t) => [t.value, t.label]))

export function Templates() {
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"

  const [templates, setTemplates] = useState([])
  const [loading, setLoading] = useState(true)
  const [nome, setNome] = useState("")
  const [tipo, setTipo] = useState(TIPO_OPTIONS[0].value)
  const [arquivo, setArquivo] = useState(null)
  const [uploading, setUploading] = useState(false)
  const [removingId, setRemovingId] = useState(null)
  const fileInputRef = useRef(null)

  const fetchTemplates = useCallback(async () => {
    setLoading(true)
    try {
      const data = await documentTemplatesApi.list()
      setTemplates(data ?? [])
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar os templates.")
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchTemplates()
  }, [fetchTemplates])

  function handleFileChosen(event) {
    const file = event.target.files?.[0]
    event.target.value = "" // permite escolher o mesmo arquivo de novo depois
    if (!file) return
    if (!file.name.toLowerCase().endsWith(".docx")) {
      toast.error("Só arquivos .docx são aceitos.")
      return
    }
    setArquivo(file)
    if (!nome.trim()) setNome(file.name.replace(/\.docx$/i, ""))
  }

  async function handleUpload(event) {
    event.preventDefault()
    if (!arquivo) {
      toast.error("Escolha um arquivo .docx.")
      return
    }
    if (!nome.trim()) {
      toast.error("Informe o nome do template.")
      return
    }
    setUploading(true)
    try {
      await documentTemplatesApi.upload({ file: arquivo, nome: nome.trim(), tipo })
      toast.success(`Template ${nome.trim()} cadastrado com sucesso.`)
      setNome("")
      setArquivo(null)
      await fetchTemplates()
    } catch (error) {
      toast.error(error.message || "Não foi possível cadastrar o template.")
    } finally {
      setUploading(false)
    }
  }

  async function handleRemove(template) {
    setRemovingId(template.id)
    try {
      await documentTemplatesApi.remove(template.id)
      toast.success(`Template ${template.nome} excluído.`)
      setTemplates((prev) => prev.filter((t) => t.id !== template.id))
    } catch (error) {
      toast.error(error.message || "Não foi possível excluir o template.")
    } finally {
      setRemovingId(null)
    }
  }

  return (
    <Card
      title="Templates de documento"
      description="Modelos .docx com placeholders ({{nome}}, {{cpf}}, {{cargo}}, {{setor}}, {{lotacao}}, {{matricula}}, {{ano}}, {{data_atual}}...) usados pra gerar declarações, atestados e ofícios a partir da ficha de um funcionário ou estagiário."
    >
      {canWrite && (
        <form onSubmit={handleUpload} className="mb-5 flex flex-wrap items-end gap-3">
          <label className={`min-w-[220px] flex-1 ${FIELD_LABEL}`}>
            <span>Nome do template</span>
            <div className={FIELD_WRAP}>
              <input
                type="text"
                placeholder="Ex: Declaração de vínculo"
                value={nome}
                onChange={(event) => setNome(event.target.value)}
                className={FIELD_INPUT}
              />
            </div>
          </label>

          <label className={`w-44 ${FIELD_LABEL}`}>
            <span>Tipo</span>
            <div className={FIELD_WRAP}>
              <select value={tipo} onChange={(event) => setTipo(event.target.value)} className={FIELD_INPUT}>
                {TIPO_OPTIONS.map((t) => (
                  <option key={t.value} value={t.value}>
                    {t.label}
                  </option>
                ))}
              </select>
            </div>
          </label>

          <input ref={fileInputRef} type="file" accept=".docx" className="hidden" onChange={handleFileChosen} />
          <Button type="button" variant="secondary" icon={Upload} onClick={() => fileInputRef.current?.click()}>
            {arquivo ? arquivo.name : "Escolher .docx"}
          </Button>

          <Button type="submit" variant="primary" disabled={uploading}>
            {uploading ? "Enviando..." : "Cadastrar"}
          </Button>
        </form>
      )}

      {loading ? (
        <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
          <Loader2 size={18} className="animate-spin" />
          Carregando...
        </div>
      ) : templates.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhum template cadastrado ainda.</p>
      ) : (
        <div className="flex flex-col gap-1">
          {templates.map((template) => (
            <div
              key={template.id}
              className="flex items-center gap-4 border-b border-[var(--color-border-light)] py-3 last:border-b-0 max-sm:flex-wrap"
            >
              <span className="flex h-9 w-9 flex-shrink-0 items-center justify-center rounded-full bg-sky-800/10 text-sky-800 dark:bg-sky-400/15 dark:text-sky-400">
                <FileText size={16} />
              </span>
              <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="text-sm font-semibold text-[var(--color-text-h)]">{template.nome}</span>
                <span className="text-xs text-[var(--color-text-muted)]">
                  cadastrado em {new Date(template.created_at).toLocaleString("pt-BR")}
                </span>
              </div>
              {template.tipo && (
                <span className={`${STATUS_BADGE} ${STATUS_BADGE_SECONDARY} flex-shrink-0`}>
                  {TIPO_LABEL[template.tipo] ?? template.tipo}
                </span>
              )}
              {canWrite && (
                <Button
                  variant="ghost"
                  icon={removingId === template.id ? Loader2 : Trash2}
                  disabled={removingId === template.id}
                  onClick={() => handleRemove(template)}
                  aria-label={`Excluir ${template.nome}`}
                >
                  Excluir
                </Button>
              )}
            </div>
          ))}
        </div>
      )}
    </Card>
  )
}
