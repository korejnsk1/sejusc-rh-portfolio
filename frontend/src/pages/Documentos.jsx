import { memo, useCallback, useEffect, useMemo, useState } from "react"
import { toast } from "sonner"
import { FileDown, Files, Loader2, Search, X } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { Checkbox } from "../components/ui/Checkbox"
import { Pagination } from "../components/ui/Pagination"
import { funcionariosApi } from "../lib/funcionariosApi"
import { setoresApi } from "../lib/setoresApi"
import { documentTemplatesApi } from "../lib/documentTemplatesApi"
import { listarTodosAtivos } from "../lib/api"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../styles/uiClasses"

const CURRENT_YEAR = new Date().getFullYear()
const YEAR_OPTIONS = [CURRENT_YEAR - 1, CURRENT_YEAR, CURRENT_YEAR + 1]
const PAGE_LIMIT = 24
const GRID = "grid grid-cols-[40px_1.6fr_1fr_1.2fr_1.2fr] items-center gap-3 px-4"

// Memoizada pelo mesmo motivo das linhas de Frequencia.jsx: sem isso,
// cada clique num checkbox reconcilia a página inteira.
const ServidorRow = memo(function ServidorRow({ servidor, checked, onToggle }) {
  return (
    <div className={`${GRID} border-t border-[var(--color-border-light)] py-3 hover:bg-[var(--color-surface-alt)]`}>
      <Checkbox checked={checked} onChange={() => onToggle(servidor.id)} ariaLabel={`Selecionar ${servidor.nome}`} />
      <span className="truncate text-sm font-semibold text-[var(--color-text-h)]">{servidor.nome}</span>
      <span className="truncate text-sm text-[var(--color-text)]">{servidor.matricula || "—"}</span>
      <span className="truncate text-sm text-[var(--color-text)]">{servidor.cargo || "—"}</span>
      <span className="truncate text-sm text-[var(--color-text)]">{servidor.secretaria_lotacao || "—"}</span>
    </div>
  )
})

// Gera um modelo (.docx cadastrado em /administracao/templates, ex.:
// Declaração Anual de Bens) pra um ou vários servidores de uma vez. Um
// selecionado baixa o .docx direto; vários baixam um .zip. A geração pra
// uma pessoa só também continua na ficha dela (GerarDocumentoSection).
export function Documentos() {
  const [templates, setTemplates] = useState([])
  const [templateId, setTemplateId] = useState("")
  const [ano, setAno] = useState(CURRENT_YEAR)
  const [servidores, setServidores] = useState([])
  const [setores, setSetores] = useState([])
  const [loading, setLoading] = useState(true)
  const [busca, setBusca] = useState("")
  const [setorId, setSetorId] = useState("")
  const [offset, setOffset] = useState(0)
  const [selecionados, setSelecionados] = useState(new Set())
  const [gerando, setGerando] = useState(false)

  useEffect(() => {
    documentTemplatesApi
      .list()
      .then((data) => {
        setTemplates(data ?? [])
        if (data?.length === 1) setTemplateId(String(data[0].id))
      })
      .catch((error) => toast.error(error.message || "Não foi possível carregar os modelos."))
    listarTodosAtivos(funcionariosApi)
      .then(setServidores)
      .catch((error) => toast.error(error.message || "Não foi possível carregar os servidores."))
      .finally(() => setLoading(false))
    setoresApi
      .list(true)
      .then((data) => setSetores(data ?? []))
      .catch((error) => toast.error(error.message || "Não foi possível carregar os setores."))
  }, [])

  const filtrados = useMemo(() => {
    const termo = busca.trim().toLowerCase()
    return servidores.filter(
      (s) =>
        (!setorId || s.setor_id === Number(setorId)) &&
        (!termo || s.nome.toLowerCase().includes(termo) || (s.matricula ?? "").toLowerCase().includes(termo)),
    )
  }, [servidores, busca, setorId])

  useEffect(() => {
    setOffset(0)
  }, [busca, setorId])

  const pagina = Math.floor(offset / PAGE_LIMIT) + 1
  const totalPaginas = Math.max(1, Math.ceil(filtrados.length / PAGE_LIMIT))
  const visiveis = filtrados.slice(offset, offset + PAGE_LIMIT)

  // "Selecionar todos" vale pro filtro inteiro (todas as páginas) e SOMA
  // ao que já estava marcado — dá pra juntar dois setores num lote só.
  const todosMarcados = filtrados.length > 0 && filtrados.every((s) => selecionados.has(s.id))

  const toggle = useCallback((id) => {
    setSelecionados((prev) => {
      const next = new Set(prev)
      if (!next.delete(id)) next.add(id)
      return next
    })
  }, [])

  function toggleTodos() {
    setSelecionados((prev) => {
      const next = new Set(prev)
      filtrados.forEach((s) => (todosMarcados ? next.delete(s.id) : next.add(s.id)))
      return next
    })
  }

  async function handleGerar() {
    if (!templateId) {
      toast.error("Escolha o modelo de documento.")
      return
    }
    const ids = [...selecionados]
    setGerando(true)
    try {
      if (ids.length === 1) {
        await documentTemplatesApi.gerar(templateId, { tipoPessoa: "funcionario", pessoaId: ids[0], ano })
        toast.success("Documento gerado com sucesso.")
      } else {
        await documentTemplatesApi.gerarLote(templateId, { tipoPessoa: "funcionario", pessoaIds: ids, ano })
        toast.success(`${ids.length} documentos gerados com sucesso.`)
      }
      setSelecionados(new Set())
    } catch (error) {
      toast.error(error.message || "Não foi possível gerar os documentos.")
    } finally {
      setGerando(false)
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <Card
        title="Gerar documentos"
        description="Escolha o modelo e os servidores. Os campos são preenchidos com os dados do cadastro."
      >
        <div className="flex flex-wrap items-end gap-x-6 gap-y-4">
          <label className={`min-w-[260px] flex-1 ${FIELD_LABEL}`}>
            <span>Modelo</span>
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

          <label className={`w-40 ${FIELD_LABEL}`}>
            <span>Ano de referência</span>
            <div className={FIELD_WRAP}>
              <select value={ano} onChange={(event) => setAno(Number(event.target.value))} className={FIELD_INPUT}>
                {YEAR_OPTIONS.map((y) => (
                  <option key={y} value={y}>
                    {y}
                  </option>
                ))}
              </select>
            </div>
          </label>
        </div>
      </Card>

      <Card
        title="Servidores"
        description="Marque um servidor para baixar o documento Word. Para gerar em massa, marque vários (ou todos, na caixa do cabeçalho) e baixe um ZIP com um documento por servidor."
        actions={
          <div className="flex flex-wrap items-center gap-3">
            {selecionados.size > 0 && (
              <button
                type="button"
                onClick={() => setSelecionados(new Set())}
                className="inline-flex items-center gap-1 border-0 bg-transparent p-0 text-xs font-semibold text-[var(--color-text-muted)] transition-colors hover:text-[var(--color-text-h)]"
              >
                <X size={13} />
                Limpar seleção
              </button>
            )}
            <span className="text-xs font-semibold text-[var(--color-text-muted)]">
              {selecionados.size} selecionado{selecionados.size === 1 ? "" : "s"}
            </span>
            {/* Dois botões sempre visíveis (e não um que troca de rótulo):
                assim dá pra ver que existe geração em massa antes de marcar
                alguém. */}
            <Button
              variant="secondary"
              icon={FileDown}
              onClick={handleGerar}
              disabled={gerando || selecionados.size !== 1}
              title="Marque um servidor para baixar o documento dele"
            >
              Gerar documento
            </Button>
            <Button
              variant="primary"
              icon={gerando ? Loader2 : Files}
              onClick={handleGerar}
              disabled={gerando || selecionados.size < 2}
              title="Marque dois ou mais servidores para baixar um ZIP"
            >
              {gerando ? "Gerando..." : `Gerar em massa${selecionados.size > 1 ? ` (${selecionados.size})` : ""}`}
            </Button>
          </div>
        }
      >
        {loading ? (
          <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
            <Loader2 size={18} className="animate-spin" />
            Carregando...
          </div>
        ) : (
          <div className="flex flex-col gap-3">
            <div className="flex flex-wrap gap-3">
              <div className={`min-w-[220px] max-w-sm flex-1 ${FIELD_WRAP}`}>
                <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
                <input
                  type="text"
                  placeholder="Buscar por nome ou matrícula..."
                  aria-label="Buscar servidor por nome ou matrícula"
                  value={busca}
                  onChange={(event) => setBusca(event.target.value)}
                  className={FIELD_INPUT}
                />
              </div>
              <div className={`w-64 ${FIELD_WRAP}`}>
                <select
                  aria-label="Filtrar por setor"
                  value={setorId}
                  onChange={(event) => setSetorId(event.target.value)}
                  className={FIELD_INPUT}
                >
                  <option value="">Todos os setores</option>
                  {setores.map((setor) => (
                    <option key={setor.id} value={setor.id}>
                      {setor.nome}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            {filtrados.length === 0 ? (
              <p className={PLACEHOLDER_TEXT}>Nenhum servidor ativo encontrado.</p>
            ) : (
              <>
                <div className="overflow-hidden rounded-xl border border-[var(--color-border-light)]">
                  <div
                    className={`${GRID} bg-[var(--color-surface-alt)] py-2.5 text-xs font-semibold tracking-wide text-[var(--color-text-muted)] uppercase`}
                  >
                    <Checkbox
                      checked={todosMarcados}
                      onChange={toggleTodos}
                      ariaLabel="Selecionar todos os servidores filtrados"
                    />
                    <span>Nome</span>
                    <span>Matrícula</span>
                    <span>Cargo</span>
                    <span>Lotação</span>
                  </div>
                  {visiveis.map((servidor) => (
                    <ServidorRow
                      key={servidor.id}
                      servidor={servidor}
                      checked={selecionados.has(servidor.id)}
                      onToggle={toggle}
                    />
                  ))}
                </div>

                <div className="flex flex-wrap items-center justify-between gap-3">
                  <span className="text-xs text-[var(--color-text-muted)]">
                    {filtrados.length} servidor{filtrados.length === 1 ? "" : "es"} · página {pagina} de {totalPaginas}
                  </span>
                  <Pagination
                    page={pagina}
                    totalPages={totalPaginas}
                    onChange={(next) => setOffset((next - 1) * PAGE_LIMIT)}
                  />
                </div>
              </>
            )}
          </div>
        )}
      </Card>
    </div>
  )
}
