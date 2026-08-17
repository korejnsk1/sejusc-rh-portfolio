import { useEffect, useState } from "react"
import { toast } from "sonner"
import { Download, FileWarning, Loader2 } from "lucide-react"
import { Modal } from "../ui/Modal"
import { Button } from "../ui/Button"
import { documentosApi } from "../../lib/documentosApi"
import { PLACEHOLDER_TEXT } from "../../styles/uiClasses"

// Só imagem e PDF têm preview nativo no navegador — os únicos outros tipos
// aceitos no upload (.doc/.docx, ver validate.Documento no backend) não têm
// como renderizar inline sem um serviço externo de conversão, que exigiria
// expor o arquivo por URL pública (o storage é protegido por auth, então
// isso não é uma opção aqui).
const MIME_BY_EXT = {
  pdf: "application/pdf",
  jpg: "image/jpeg",
  jpeg: "image/jpeg",
  png: "image/png",
}

function kindFor(filename) {
  const ext = filename?.split(".").pop()?.toLowerCase()
  if (ext === "pdf") return "pdf"
  if (ext === "jpg" || ext === "jpeg" || ext === "png") return "image"
  return "other"
}

export function DocumentPreviewModal({ doc, onClose }) {
  const [loading, setLoading] = useState(false)
  const [blobUrl, setBlobUrl] = useState(null)
  const [downloading, setDownloading] = useState(false)

  useEffect(() => {
    if (!doc) return
    let cancelled = false
    let objectUrl = null

    setLoading(true)
    documentosApi
      .fetchBlob(doc.id)
      .then(({ blob }) => {
        if (cancelled) return
        // O backend sempre responde application/octet-stream (ver
        // documento_handler.go) — sem "retipar" o blob pelo MIME real, o
        // navegador não sabe que é uma imagem/PDF pra renderizar inline.
        const mime = MIME_BY_EXT[doc.nome_original?.split(".").pop()?.toLowerCase()]
        const typed = mime ? new Blob([blob], { type: mime }) : blob
        objectUrl = URL.createObjectURL(typed)
        setBlobUrl(objectUrl)
      })
      .catch((error) => {
        if (!cancelled) toast.error(error.message || "Não foi possível carregar a pré-visualização.")
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })

    return () => {
      cancelled = true
      if (objectUrl) URL.revokeObjectURL(objectUrl)
      setBlobUrl(null)
    }
  }, [doc])

  async function handleDownload() {
    setDownloading(true)
    try {
      await documentosApi.download(doc.id, doc.nome_original)
    } catch (error) {
      toast.error(error.message || "Não foi possível baixar o documento.")
    } finally {
      setDownloading(false)
    }
  }

  const kind = doc ? kindFor(doc.nome_original) : null

  return (
    <Modal open={Boolean(doc)} onClose={onClose} title={doc?.nome_original ?? ""} size="xl">
      {doc && (
        <div className="flex flex-col gap-4">
          <div className="flex min-h-[300px] items-center justify-center overflow-hidden rounded-2xl bg-[var(--color-surface-alt)]">
            {loading ? (
              <div className="flex flex-col items-center gap-2 py-16 text-[var(--color-text-muted)]">
                <Loader2 size={20} className="animate-spin" />
                Carregando pré-visualização...
              </div>
            ) : !blobUrl ? (
              <p className={`${PLACEHOLDER_TEXT} py-16`}>Não foi possível carregar o arquivo.</p>
            ) : kind === "image" ? (
              <img src={blobUrl} alt={doc.nome_original} className="max-h-[65vh] w-full object-contain" />
            ) : kind === "pdf" ? (
              <iframe src={blobUrl} title={doc.nome_original} className="h-[65vh] w-full border-0" />
            ) : (
              <div className="flex flex-col items-center gap-2 py-16 text-center text-[var(--color-text-muted)]">
                <FileWarning size={28} />
                <p className={PLACEHOLDER_TEXT}>Pré-visualização não disponível para este tipo de arquivo.</p>
              </div>
            )}
          </div>

          <div className="flex justify-end">
            <Button type="button" variant="secondary" disabled={downloading} onClick={handleDownload}>
              {downloading ? <Loader2 size={16} className="animate-spin" /> : <Download size={16} />}
              {downloading ? "Baixando..." : "Baixar"}
            </Button>
          </div>
        </div>
      )}
    </Modal>
  )
}
