import { useCallback, useEffect, useRef, useState } from "react"
import { toast } from "sonner"
import { ArchiveRestore, Download, Loader2, Paperclip, Trash2, Upload } from "lucide-react"
import { Button } from "../ui/Button"
import { Switch } from "../ui/Switch"
import { documentosApi } from "../../lib/documentosApi"
import { FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT, STATUS_BADGE, STATUS_BADGE_SUCCESS, STATUS_BADGE_WARNING } from "../../styles/uiClasses"

const STATUS_LABEL = { ativo: "Ativo", arquivado: "Arquivado" }
const STATUS_CLASS = { ativo: STATUS_BADGE_SUCCESS, arquivado: STATUS_BADGE_WARNING }

function formatSize(bytes) {
  if (!bytes) return ""
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(0)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

// Anexos de funcionário/estagiário — mesma UI pras duas fichas, só troca o
// "dono" (funcionario_id x estagiario_id, nunca os dois juntos, ver
// CHECK chk_documentos_dono no schema). "Removidos" (soft-delete) não
// aparecem aqui: o endpoint de listagem já não devolve status=removido.
export function DocumentsSection({ ownerId, ownerType, canWrite }) {
  const [documents, setDocuments] = useState([])
  const [loading, setLoading] = useState(false)
  const [incluirArquivados, setIncluirArquivados] = useState(false)
  const [tipoDocumento, setTipoDocumento] = useState("")
  const [uploading, setUploading] = useState(false)
  const [busyId, setBusyId] = useState(null)
  const fileInputRef = useRef(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const data =
        ownerType === "funcionario"
          ? await documentosApi.listPorFuncionario(ownerId, incluirArquivados)
          : await documentosApi.listPorEstagiario(ownerId, incluirArquivados)
      setDocuments(data ?? [])
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar os documentos.")
    } finally {
      setLoading(false)
    }
  }, [ownerId, ownerType, incluirArquivados])

  useEffect(() => {
    load()
  }, [load])

  async function handleUpload(event) {
    const file = event.target.files?.[0]
    event.target.value = ""
    if (!file) return

    setUploading(true)
    try {
      await documentosApi.upload({
        file,
        tipoDocumento: tipoDocumento.trim() || undefined,
        funcionarioId: ownerType === "funcionario" ? ownerId : undefined,
        estagiarioId: ownerType === "estagiario" ? ownerId : undefined,
      })
      toast.success("Documento anexado.")
      setTipoDocumento("")
      await load()
    } catch (error) {
      toast.error(error.message || "Não foi possível anexar o documento.")
    } finally {
      setUploading(false)
    }
  }

  async function handleDownload(doc) {
    try {
      await documentosApi.download(doc.id, doc.nome_original)
    } catch (error) {
      toast.error(error.message || "Não foi possível baixar o documento.")
    }
  }

  async function handleToggleArquivado(doc) {
    setBusyId(doc.id)
    try {
      if (doc.status === "arquivado") {
        await documentosApi.reativar(doc.id)
        toast.success("Documento reativado.")
      } else {
        await documentosApi.arquivar(doc.id)
        toast.success("Documento arquivado.")
      }
      await load()
    } catch (error) {
      toast.error(error.message || "Não foi possível atualizar o documento.")
    } finally {
      setBusyId(null)
    }
  }

  async function handleRemove(doc) {
    setBusyId(doc.id)
    try {
      await documentosApi.remove(doc.id)
      toast.success("Documento removido.")
      await load()
    } catch (error) {
      toast.error(error.message || "Não foi possível remover o documento.")
    } finally {
      setBusyId(null)
    }
  }

  return (
    <div className="flex flex-col gap-3">
      <div className="flex items-center justify-end gap-2">
        <span className="text-xs text-[var(--color-text-muted)]">Mostrar arquivados</span>
        <Switch checked={incluirArquivados} onChange={setIncluirArquivados} />
      </div>

      {loading ? (
        <div className="flex items-center justify-center gap-2 py-6 text-[var(--color-text-muted)]">
          <Loader2 size={16} className="animate-spin" />
          Carregando...
        </div>
      ) : documents.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhum documento anexado.</p>
      ) : (
        <div className="flex flex-col gap-1">
          {documents.map((doc) => (
            <div
              key={doc.id}
              className="flex items-center gap-3 rounded-xl px-2 py-2 text-[13px] hover:bg-[var(--color-surface-alt)]"
            >
              <Paperclip size={15} className="flex-shrink-0 text-[var(--color-text-muted)]" />
              <div className="min-w-0 flex-1">
                <p className="truncate font-medium text-[var(--color-text-h)]">{doc.nome_original}</p>
                <p className="truncate text-[11.5px] text-[var(--color-text-muted)]">
                  {doc.tipo_documento || "Sem tipo"}
                  {doc.tamanho_bytes ? ` · ${formatSize(doc.tamanho_bytes)}` : ""}
                </p>
              </div>
              <span className={`${STATUS_BADGE} ${STATUS_CLASS[doc.status] ?? STATUS_BADGE_WARNING}`}>
                {STATUS_LABEL[doc.status] ?? doc.status}
              </span>
              <button
                type="button"
                className="flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-[var(--color-text-muted)] transition-colors hover:text-sky-600"
                onClick={() => handleDownload(doc)}
                aria-label="Baixar"
                title="Baixar"
              >
                <Download size={15} />
              </button>
              {canWrite && (
                <>
                  <button
                    type="button"
                    className="flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-[var(--color-text-muted)] transition-colors hover:text-amber-600"
                    onClick={() => handleToggleArquivado(doc)}
                    disabled={busyId === doc.id}
                    aria-label={doc.status === "arquivado" ? "Reativar" : "Arquivar"}
                    title={doc.status === "arquivado" ? "Reativar" : "Arquivar"}
                  >
                    {busyId === doc.id ? <Loader2 size={15} className="animate-spin" /> : <ArchiveRestore size={15} />}
                  </button>
                  <button
                    type="button"
                    className="flex flex-shrink-0 items-center border-0 bg-transparent p-1 text-[var(--color-text-muted)] transition-colors hover:text-rose-500"
                    onClick={() => handleRemove(doc)}
                    disabled={busyId === doc.id}
                    aria-label="Remover"
                    title="Remover"
                  >
                    <Trash2 size={15} />
                  </button>
                </>
              )}
            </div>
          ))}
        </div>
      )}

      {canWrite && (
        <div className="flex flex-wrap items-end gap-2 border-t border-[var(--color-border-light)] pt-3">
          <div className={`min-w-[140px] flex-1 ${FIELD_WRAP}`}>
            <input
              type="text"
              placeholder="Tipo (ex.: RG, Diploma) — opcional"
              value={tipoDocumento}
              onChange={(event) => setTipoDocumento(event.target.value)}
              className={FIELD_INPUT}
            />
          </div>
          <input ref={fileInputRef} type="file" className="hidden" onChange={handleUpload} />
          <Button
            type="button"
            variant="secondary"
            disabled={uploading}
            className="flex-shrink-0"
            onClick={() => fileInputRef.current?.click()}
          >
            {uploading ? <Loader2 size={16} className="animate-spin" /> : <Upload size={16} />}
            {uploading ? "Enviando..." : "Anexar arquivo"}
          </Button>
        </div>
      )}
    </div>
  )
}
