import { useCallback, useEffect, useRef, useState } from "react"
import { toast } from "sonner"
import { Download, Loader2, Trash2 } from "lucide-react"
import { documentosApi } from "../../lib/documentosApi"
import { DocumentPreviewModal } from "./DocumentPreviewModal"

// Checklist fixo de documentos pessoais pedidos no cadastro — mesma lista
// pra funcionário e estagiário. `tipo_documento` é texto livre no backend
// (ver models.Documento), então esses rótulos são só uma convenção do
// frontend: cada linha procura, na lista real de anexos, o documento ativo
// mais recente com esse `tipo_documento` exato.
const DOCUMENT_TYPES = [
  "RG",
  "CPF",
  "Título de eleitor",
  "PIS/PASEP",
  "Certidão de reservista",
  "Comprovante de escolaridade",
  "Foto 3x4",
  "Certidão de nascimento",
  "Currículo",
]

const VER_BTN =
  "inline-flex flex-shrink-0 items-center justify-center rounded-full border border-[var(--color-border)] px-4 py-1.5 text-[11px] font-bold tracking-wide text-[var(--color-text-muted)] uppercase transition-all duration-150 hover:bg-[var(--color-surface-hover)] active:scale-95 disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:bg-transparent"

const ANEXAR_BTN =
  "inline-flex flex-shrink-0 items-center justify-center gap-1.5 rounded-full border-2 border-sky-800 px-4 py-1.5 text-[11px] font-black tracking-wide text-sky-800 uppercase transition-all duration-150 hover:bg-sky-800 hover:text-white active:scale-95 disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:bg-transparent disabled:hover:text-sky-800 dark:border-sky-400 dark:text-sky-400 dark:hover:bg-sky-400 dark:hover:text-slate-900 dark:disabled:hover:text-sky-400"

const DOWNLOAD_BTN =
  "flex h-[30px] w-[30px] flex-shrink-0 items-center justify-center rounded-full border border-[var(--color-border)] text-[var(--color-text-muted)] transition-all duration-150 hover:bg-[var(--color-surface-hover)] hover:text-[var(--color-text-h)] active:scale-90 disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:bg-transparent"

const REMOVE_BTN =
  "flex h-[30px] w-[30px] flex-shrink-0 items-center justify-center rounded-full border border-[var(--color-border)] text-[var(--color-text-muted)] transition-all duration-150 hover:border-rose-500 hover:bg-rose-500/10 hover:text-rose-500 active:scale-90 disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:border-[var(--color-border)] disabled:hover:bg-transparent disabled:hover:text-[var(--color-text-muted)]"

// Anexos de funcionário/estagiário — mesma UI pras duas fichas, só troca o
// "dono" (funcionario_id x estagiario_id, nunca os dois juntos, ver
// CHECK chk_documentos_dono no schema).
export function DocumentsSection({ ownerId, ownerType, canWrite }) {
  const [documents, setDocuments] = useState([])
  const [loading, setLoading] = useState(true)
  const [uploadingType, setUploadingType] = useState(null)
  const [downloadingId, setDownloadingId] = useState(null)
  const [removingId, setRemovingId] = useState(null)
  const [previewDoc, setPreviewDoc] = useState(null)
  const fileInputRef = useRef(null)
  const pendingTypeRef = useRef(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const data =
        ownerType === "funcionario"
          ? await documentosApi.listPorFuncionario(ownerId)
          : await documentosApi.listPorEstagiario(ownerId)
      setDocuments(data ?? [])
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar os documentos.")
    } finally {
      setLoading(false)
    }
  }, [ownerId, ownerType])

  useEffect(() => {
    load()
  }, [load])

  function docFor(tipo) {
    const matches = documents.filter((d) => d.tipo_documento === tipo)
    if (matches.length === 0) return null
    return matches.reduce((latest, d) => (new Date(d.created_at) > new Date(latest.created_at) ? d : latest))
  }

  function handleAnexarClick(tipo) {
    pendingTypeRef.current = tipo
    fileInputRef.current?.click()
  }

  async function handleFileChosen(event) {
    const file = event.target.files?.[0]
    const tipo = pendingTypeRef.current
    event.target.value = ""
    if (!file || !tipo) return

    setUploadingType(tipo)
    try {
      await documentosApi.upload({
        file,
        tipoDocumento: tipo,
        funcionarioId: ownerType === "funcionario" ? ownerId : undefined,
        estagiarioId: ownerType === "estagiario" ? ownerId : undefined,
      })
      toast.success(`${tipo} anexado.`)
      await load()
    } catch (error) {
      toast.error(error.message || "Não foi possível anexar o documento.")
    } finally {
      setUploadingType(null)
    }
  }

  async function handleDownload(doc) {
    setDownloadingId(doc.id)
    try {
      await documentosApi.download(doc.id, doc.nome_original)
    } catch (error) {
      toast.error(error.message || "Não foi possível baixar o documento.")
    } finally {
      setDownloadingId(null)
    }
  }

  async function handleRemove(doc, tipo) {
    setRemovingId(doc.id)
    try {
      await documentosApi.remove(doc.id)
      toast.success(`${tipo} removido.`)
      await load()
    } catch (error) {
      toast.error(error.message || "Não foi possível remover o documento.")
    } finally {
      setRemovingId(null)
    }
  }

  if (loading) {
    return (
      <div className="flex items-center justify-center gap-2 py-6 text-[var(--color-text-muted)]">
        <Loader2 size={16} className="animate-spin" />
        Carregando...
      </div>
    )
  }

  return (
    <>
      <input ref={fileInputRef} type="file" className="hidden" onChange={handleFileChosen} />
      <div className="flex flex-col">
        {DOCUMENT_TYPES.map((tipo) => {
          const doc = docFor(tipo)
          const uploading = uploadingType === tipo

          return (
            <div
              key={tipo}
              className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-[var(--color-border-light)] py-3.5 last:border-b-0"
            >
              <span className="w-full flex-shrink-0 text-sm font-semibold text-sky-700 sm:w-44 dark:text-sky-400">
                {tipo}
              </span>
              <span className="min-w-0 flex-1 truncate text-[13px] text-[var(--color-text-muted)]">
                {doc ? doc.nome_original : "Nenhum arquivo anexado"}
              </span>
              <div className="flex flex-shrink-0 items-center gap-2">
                <button type="button" className={VER_BTN} disabled={!doc} onClick={() => doc && setPreviewDoc(doc)}>
                  Ver
                </button>
                <button
                  type="button"
                  className={DOWNLOAD_BTN}
                  disabled={!doc || downloadingId === doc?.id}
                  onClick={() => doc && handleDownload(doc)}
                  aria-label={`Baixar ${tipo}`}
                  title="Baixar"
                >
                  {downloadingId === doc?.id ? (
                    <Loader2 size={14} className="animate-spin" />
                  ) : (
                    <Download size={14} />
                  )}
                </button>
                {canWrite && doc && (
                  <button
                    type="button"
                    className={REMOVE_BTN}
                    disabled={removingId === doc.id}
                    onClick={() => handleRemove(doc, tipo)}
                    aria-label={`Remover ${tipo}`}
                    title="Remover"
                  >
                    {removingId === doc.id ? <Loader2 size={14} className="animate-spin" /> : <Trash2 size={14} />}
                  </button>
                )}
                {canWrite && (
                  <button
                    type="button"
                    className={ANEXAR_BTN}
                    disabled={uploading}
                    onClick={() => handleAnexarClick(tipo)}
                  >
                    {uploading && <Loader2 size={12} className="animate-spin" />}
                    {uploading ? "Enviando" : "Anexar"}
                  </button>
                )}
              </div>
            </div>
          )
        })}
      </div>

      <DocumentPreviewModal doc={previewDoc} onClose={() => setPreviewDoc(null)} />
    </>
  )
}
