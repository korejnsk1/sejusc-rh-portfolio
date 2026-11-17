import { memo, useCallback, useEffect, useMemo, useState } from "react"
import { toast } from "sonner"
import { Download, FileDown, Loader2, Search, X } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { RadioGroup } from "../components/ui/RadioGroup"
import { Checkbox } from "../components/ui/Checkbox"
import { Pagination } from "../components/ui/Pagination"
import { useAuth } from "../context/AuthContext"
import { funcionariosApi } from "../lib/funcionariosApi"
import { estagiariosApi } from "../lib/estagiariosApi"
import { setoresApi } from "../lib/setoresApi"
import { frequenciaApi } from "../lib/frequenciaApi"
import { saveBlob } from "../lib/api"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../styles/uiClasses"

const GERAR_POR_OPTIONS = [
  { value: "setores", label: "Setores" },
  { value: "servidores", label: "Servidores" },
  { value: "estagiarios", label: "Estagiários" },
]

const MONTHS = [
  "Janeiro",
  "Fevereiro",
  "Março",
  "Abril",
  "Maio",
  "Junho",
  "Julho",
  "Agosto",
  "Setembro",
  "Outubro",
  "Novembro",
  "Dezembro",
]

const pad2 = (n) => String(n).padStart(2, "0")
const ultimoDiaDoMes = (ano, mes) => new Date(ano, mes, 0).getDate()

const CURRENT_YEAR = new Date().getFullYear()
const YEAR_OPTIONS = [CURRENT_YEAR - 1, CURRENT_YEAR, CURRENT_YEAR + 1]
const ZIP_LIMIT = 5
// Mesmo tamanho de página de Funcionarios.jsx/Estagiarios.jsx. Paginação
// aqui é client-side (os setores/funcionários já vêm inteiros do backend,
// necessário pra contagem por setor e pra "selecionar todos" cobrir o
// conjunto filtrado inteiro, não só a página visível) — mas o motivo de
// paginar é o mesmo: nunca ter mais que PAGE_LIMIT linhas montadas ao
// mesmo tempo.
const PAGE_LIMIT = 24

// Linhas memoizadas: mesmo paginado, sem isso qualquer clique num checkbox
// recria e reconcilia TODAS as linhas da página a cada render do
// componente pai. Antes desta reescrita, sem paginação nenhuma (500
// linhas soltas), isso travava a aba inteira por >1,5s a cada clique. Só
// funciona de verdade se os handlers passados como prop forem estáveis
// (useCallback) — senão toda linha "acha" que uma prop mudou (nova
// função) e o memo não evita nada.
const SectorRow = memo(function SectorRow({ setorId, nome, count, checked, onToggle }) {
  return (
    <div className="grid grid-cols-[40px_1fr_140px] items-center gap-3 border-t border-[var(--color-border-light)] px-4 py-3 hover:bg-[var(--color-surface-alt)]">
      <Checkbox checked={checked} onChange={() => onToggle(setorId)} ariaLabel={`Selecionar setor ${nome}`} />
      <span className="truncate text-sm font-semibold text-[var(--color-text-h)]">{nome}</span>
      <span className="text-sm text-[var(--color-text)]">{count}</span>
    </div>
  )
})

const EmployeeRow = memo(function EmployeeRow({ funcionario, checked, onToggle, isDownloading, onDownload }) {
  return (
    <div className="grid grid-cols-[40px_1.4fr_1fr_1fr_100px] items-center gap-3 border-t border-[var(--color-border-light)] px-4 py-3 hover:bg-[var(--color-surface-alt)]">
      <Checkbox checked={checked} onChange={() => onToggle(funcionario.id)} ariaLabel={`Selecionar ${funcionario.nome}`} />
      <span className="truncate text-sm font-semibold text-[var(--color-text-h)]">{funcionario.nome}</span>
      <span className="truncate text-sm text-[var(--color-text)]">{funcionario.cargo || "—"}</span>
      <span className="truncate text-sm text-[var(--color-text)]">{funcionario.secretaria_lotacao || "—"}</span>
      <Button
        variant="ghost"
        icon={isDownloading ? Loader2 : Download}
        disabled={isDownloading}
        onClick={() => onDownload(funcionario)}
        aria-label={`Baixar folha de ${funcionario.nome}`}
      >
        Baixar
      </Button>
    </div>
  )
})

export function Frequencia() {
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"

  const now = new Date()
  const [year, setYear] = useState(now.getFullYear())
  const [month, setMonth] = useState(now.getMonth() + 1)
  // "mes" = período padrão (mês inteiro pra servidor, 21 a 20 pra
  // estagiário); "intervalo" = só os dias diaInicio..diaFim do mês
  // selecionado (backend: ?dia_inicio=&dia_fim=).
  const [periodoTipo, setPeriodoTipo] = useState("mes")
  const [diaInicio, setDiaInicio] = useState(1)
  const [diaFim, setDiaFim] = useState(() => ultimoDiaDoMes(now.getFullYear(), now.getMonth() + 1))
  const [gerarPor, setGerarPor] = useState("setores")
  const [sectorSearch, setSectorSearch] = useState("")
  const [employeeSearch, setEmployeeSearch] = useState("")
  const [internSearch, setInternSearch] = useState("")
  const [selectedSectors, setSelectedSectors] = useState(new Set())
  const [selectedEmployees, setSelectedEmployees] = useState(new Set())
  const [selectedInterns, setSelectedInterns] = useState(new Set())
  const [sectorOffset, setSectorOffset] = useState(0)
  const [employeeOffset, setEmployeeOffset] = useState(0)
  const [internOffset, setInternOffset] = useState(0)
  const [generating, setGenerating] = useState(false)
  const [downloadingId, setDownloadingId] = useState(null)

  const [funcionarios, setFuncionarios] = useState([])
  const [loadingFuncionarios, setLoadingFuncionarios] = useState(true)
  const [estagiarios, setEstagiarios] = useState([])
  const [loadingEstagiarios, setLoadingEstagiarios] = useState(true)
  const [setoresList, setSetoresList] = useState([])

  const ultimoDia = ultimoDiaDoMes(year, month)
  const intervalo = periodoTipo === "intervalo"

  // Ao trocar de mês/ano o intervalo pode ficar fora do mês novo (ex.:
  // 31 → fevereiro) — encosta no último dia válido.
  useEffect(() => {
    setDiaInicio((d) => Math.min(d, ultimoDia))
    setDiaFim((d) => Math.min(d, ultimoDia))
  }, [ultimoDia])

  // Parâmetros de período enviados em todas as rotas de frequência.
  const periodParams = useMemo(
    () => (intervalo ? { ano: year, mes: month, dia_inicio: diaInicio, dia_fim: diaFim } : { ano: year, mes: month }),
    [intervalo, year, month, diaInicio, diaFim],
  )
  const periodoTexto = intervalo
    ? `${pad2(diaInicio)} a ${pad2(diaFim)} de ${MONTHS[month - 1]}/${year}`
    : `${MONTHS[month - 1]}/${year}`

  useEffect(() => {
    // Esta tela precisa de TODOS os servidores ativos de uma vez (contagem
    // por setor, "selecionar todos" cobrindo o conjunto inteiro). O
    // backend limita cada página a 200 (paginationParams em
    // funcionario_handler: pedir limit acima do teto cai pro padrão de
    // 50, não pro teto), então buscamos página por página até completar
    // o total — senão a lista some depois dos ~50 primeiros nomes.
    async function carregarTodosAtivos(api) {
      const PAGINA = 200
      let offset = 0
      let todos = []
      for (;;) {
        const data = await api.list({ status: "ativo", limit: PAGINA, offset })
        const items = data?.items ?? []
        todos = todos.concat(items)
        const total = data?.total ?? todos.length
        if (items.length === 0 || todos.length >= total) break
        offset += PAGINA
      }
      return todos
    }

    carregarTodosAtivos(funcionariosApi)
      .then(setFuncionarios)
      .catch((error) => toast.error(error.message || "Não foi possível carregar os funcionários."))
      .finally(() => setLoadingFuncionarios(false))
    carregarTodosAtivos(estagiariosApi)
      .then(setEstagiarios)
      .catch((error) => toast.error(error.message || "Não foi possível carregar os estagiários."))
      .finally(() => setLoadingEstagiarios(false))
    setoresApi
      .list(true)
      .then((data) => setSetoresList(data ?? []))
      .catch((error) => toast.error(error.message || "Não foi possível carregar os setores."))
  }, [])

  // POST /api/frequencia/zip exige setor_id (não mais o texto da
  // lotação) — contagem de funcionários ativos por setor pra exibir na
  // tabela vem do que já carregamos de /funcionarios.
  const lotacoes = useMemo(() => {
    const counts = new Map()
    funcionarios.forEach((f) => {
      if (f.setor_id == null) return
      counts.set(f.setor_id, (counts.get(f.setor_id) ?? 0) + 1)
    })
    return setoresList
      .map((setor) => ({ setorId: setor.id, nome: setor.nome, count: counts.get(setor.id) ?? 0 }))
      .sort((a, b) => a.nome.localeCompare(b.nome))
  }, [funcionarios, setoresList])

  const filteredLotacoes = useMemo(() => {
    const term = sectorSearch.trim().toLowerCase()
    if (!term) return lotacoes
    return lotacoes.filter((l) => l.nome.toLowerCase().includes(term))
  }, [lotacoes, sectorSearch])

  const filteredFuncionarios = useMemo(() => {
    const term = employeeSearch.trim().toLowerCase()
    if (!term) return funcionarios
    return funcionarios.filter((f) => f.nome.toLowerCase().includes(term))
  }, [funcionarios, employeeSearch])

  const filteredEstagiarios = useMemo(() => {
    const term = internSearch.trim().toLowerCase()
    if (!term) return estagiarios
    return estagiarios.filter((e) => e.nome.toLowerCase().includes(term))
  }, [estagiarios, internSearch])

  // Reseta a página ao mudar a busca — senão dá pra ficar numa página que
  // não existe mais pro resultado filtrado (lista "vazia" na tela).
  useEffect(() => {
    setSectorOffset(0)
  }, [sectorSearch])

  useEffect(() => {
    setEmployeeOffset(0)
  }, [employeeSearch])

  useEffect(() => {
    setInternOffset(0)
  }, [internSearch])

  const sectorPage = Math.floor(sectorOffset / PAGE_LIMIT) + 1
  const sectorTotalPages = Math.max(1, Math.ceil(filteredLotacoes.length / PAGE_LIMIT))
  const pagedLotacoes = useMemo(
    () => filteredLotacoes.slice(sectorOffset, sectorOffset + PAGE_LIMIT),
    [filteredLotacoes, sectorOffset],
  )

  const employeePage = Math.floor(employeeOffset / PAGE_LIMIT) + 1
  const employeeTotalPages = Math.max(1, Math.ceil(filteredFuncionarios.length / PAGE_LIMIT))
  const pagedFuncionarios = useMemo(
    () => filteredFuncionarios.slice(employeeOffset, employeeOffset + PAGE_LIMIT),
    [filteredFuncionarios, employeeOffset],
  )

  const internPage = Math.floor(internOffset / PAGE_LIMIT) + 1
  const internTotalPages = Math.max(1, Math.ceil(filteredEstagiarios.length / PAGE_LIMIT))
  const pagedEstagiarios = useMemo(
    () => filteredEstagiarios.slice(internOffset, internOffset + PAGE_LIMIT),
    [filteredEstagiarios, internOffset],
  )

  // "Selecionar todos" vale pro conjunto filtrado inteiro (todas as
  // páginas), não só pra página visível — faz mais sentido pro caso de uso
  // (gerar frequência em lote pra um grupo grande, não só pra uma tela).
  const allSectorsSelected = filteredLotacoes.length > 0 && selectedSectors.size === filteredLotacoes.length
  const allEmployeesSelected = filteredFuncionarios.length > 0 && selectedEmployees.size === filteredFuncionarios.length
  const allInternsSelected = filteredEstagiarios.length > 0 && selectedInterns.size === filteredEstagiarios.length

  const toggleSector = useCallback((setorId) => {
    setSelectedSectors((prev) => {
      const next = new Set(prev)
      if (next.has(setorId)) next.delete(setorId)
      else next.add(setorId)
      return next
    })
  }, [])

  function toggleAllSectors() {
    setSelectedSectors(allSectorsSelected ? new Set() : new Set(filteredLotacoes.map((l) => l.setorId)))
  }

  const toggleEmployee = useCallback((id) => {
    setSelectedEmployees((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }, [])

  function toggleAllEmployees() {
    setSelectedEmployees(allEmployeesSelected ? new Set() : new Set(filteredFuncionarios.map((f) => f.id)))
  }

  const toggleIntern = useCallback((id) => {
    setSelectedInterns((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }, [])

  function toggleAllInterns() {
    setSelectedInterns(allInternsSelected ? new Set() : new Set(filteredEstagiarios.map((e) => e.id)))
  }

  // Lotes ZIP já gerados — persistente no backend (GET /api/frequencia/zip,
  // já ordenado por created_at DESC — mais recente primeiro), visível/
  // baixável por qualquer papel; gerar é que é restrito.
  const [zipItems, setZipItems] = useState([])
  const [zipTotal, setZipTotal] = useState(0)
  const [zipOffset, setZipOffset] = useState(0)
  const [zipLoading, setZipLoading] = useState(true)

  const fetchZipList = useCallback(async () => {
    setZipLoading(true)
    try {
      const data = await frequenciaApi.listZip({ limit: ZIP_LIMIT, offset: zipOffset })
      setZipItems(data?.items ?? [])
      setZipTotal(data?.total ?? 0)
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar os lotes gerados.")
    } finally {
      setZipLoading(false)
    }
  }, [zipOffset])

  useEffect(() => {
    fetchZipList()
  }, [fetchZipList])

  async function handleGenerate() {
    if (gerarPor === "setores") {
      if (selectedSectors.size === 0) {
        toast.error("Selecione ao menos um setor para gerar.")
        return
      }
      setGenerating(true)
      let ok = 0
      for (const setorId of selectedSectors) {
        const nome = setoresList.find((s) => s.id === setorId)?.nome ?? `#${setorId}`
        try {
          await frequenciaApi.gerarZip({ ...periodParams, setor_id: setorId })
          ok++
        } catch (error) {
          toast.error(`${nome}: ${error.message || "falha ao gerar"}`)
        }
      }
      setGenerating(false)
      if (ok > 0) toast.success(`${ok} lote(s) de ${periodoTexto} gerado(s) com sucesso.`)
      setSelectedSectors(new Set())
      setZipOffset(0)
      fetchZipList()
    } else if (gerarPor === "servidores") {
      if (selectedEmployees.size === 0) {
        toast.error("Selecione ao menos um servidor para gerar.")
        return
      }
      setGenerating(true)
      let ok = 0
      for (const id of selectedEmployees) {
        const funcionario = funcionarios.find((f) => f.id === id)
        try {
          // Gera a folha no servidor e já baixa o PDF — diferente do lote
          // por setor (que fica listado em "Lotes gerados" pra baixar
          // depois), a folha individual não aparece em lugar nenhum da
          // tela, então precisa vir pro usuário na hora.
          await frequenciaApi.gerarPDF(id, periodParams)
          const { blob, filename } = await frequenciaApi.baixarPDF(id, periodParams)
          saveBlob(blob, filename)
          ok++
        } catch (error) {
          toast.error(`${funcionario?.nome ?? `#${id}`}: ${error.message || "falha ao gerar"}`)
        }
      }
      setGenerating(false)
      if (ok > 0) toast.success(`${ok} folha(s) de ${periodoTexto} gerada(s) e baixada(s).`)
      setSelectedEmployees(new Set())
    } else {
      if (selectedInterns.size === 0) {
        toast.error("Selecione ao menos um estagiário para gerar.")
        return
      }
      setGenerating(true)
      let ok = 0
      for (const id of selectedInterns) {
        const estagiario = estagiarios.find((e) => e.id === id)
        try {
          await frequenciaApi.gerarPDFEstagiario(id, periodParams)
          const { blob, filename } = await frequenciaApi.baixarPDFEstagiario(id, periodParams)
          saveBlob(blob, filename)
          ok++
        } catch (error) {
          toast.error(`${estagiario?.nome ?? `#${id}`}: ${error.message || "falha ao gerar"}`)
        }
      }
      setGenerating(false)
      if (ok > 0) toast.success(`${ok} folha(s) de ${periodoTexto} gerada(s) e baixada(s).`)
      setSelectedInterns(new Set())
    }
  }

  const handleDownloadFuncionario = useCallback(
    async (funcionario) => {
      setDownloadingId(`f-${funcionario.id}`)
      try {
        // Gera (ou regenera) a folha antes de baixar — o GET sozinho dá
        // 404 quando a folha ainda não foi gerada pra esse mês, e
        // regenerar é barato e sempre reflete os dados atuais.
        await frequenciaApi.gerarPDF(funcionario.id, periodParams)
        const { blob, filename } = await frequenciaApi.baixarPDF(funcionario.id, periodParams)
        saveBlob(blob, filename)
      } catch (error) {
        toast.error(error.message || "Não foi possível baixar a folha.")
      } finally {
        setDownloadingId(null)
      }
    },
    [periodParams],
  )

  const handleDownloadEstagiario = useCallback(
    async (estagiario) => {
      setDownloadingId(`e-${estagiario.id}`)
      try {
        await frequenciaApi.gerarPDFEstagiario(estagiario.id, periodParams)
        const { blob, filename } = await frequenciaApi.baixarPDFEstagiario(estagiario.id, periodParams)
        saveBlob(blob, filename)
      } catch (error) {
        toast.error(error.message || "Não foi possível baixar a folha.")
      } finally {
        setDownloadingId(null)
      }
    },
    [periodParams],
  )

  async function handleDownloadZip(item) {
    setDownloadingId(`z-${item.id}`)
    try {
      const { blob, filename } = await frequenciaApi.baixarZip(item.id)
      saveBlob(blob, filename)
    } catch (error) {
      toast.error(error.message || "Não foi possível baixar o lote.")
    } finally {
      setDownloadingId(null)
    }
  }

  const selectedCount =
    gerarPor === "setores" ? selectedSectors.size : gerarPor === "servidores" ? selectedEmployees.size : selectedInterns.size

  function clearSelection() {
    if (gerarPor === "setores") setSelectedSectors(new Set())
    else if (gerarPor === "servidores") setSelectedEmployees(new Set())
    else setSelectedInterns(new Set())
  }

  const zipPage = Math.floor(zipOffset / ZIP_LIMIT) + 1
  const zipTotalPages = Math.max(1, Math.ceil(zipTotal / ZIP_LIMIT))

  return (
    <div className="flex flex-col gap-6">
      <Card title="Frequência" description="Selecione o período e o público para gerar a folha de frequência.">
        <div className="flex flex-wrap items-end gap-x-6 gap-y-4">
          <label className={`w-28 ${FIELD_LABEL}`}>
            <span>Ano</span>
            <div className={FIELD_WRAP}>
              <select value={year} onChange={(event) => setYear(Number(event.target.value))} className={FIELD_INPUT}>
                {YEAR_OPTIONS.map((y) => (
                  <option key={y} value={y}>
                    {y}
                  </option>
                ))}
              </select>
            </div>
          </label>

          <label className={`w-44 ${FIELD_LABEL}`}>
            <span>Mês</span>
            <div className={FIELD_WRAP}>
              <select value={month} onChange={(event) => setMonth(Number(event.target.value))} className={FIELD_INPUT}>
                {MONTHS.map((label, index) => (
                  <option key={label} value={index + 1}>
                    {label}
                  </option>
                ))}
              </select>
            </div>
          </label>

          {canWrite && (
            <div className="flex flex-col gap-1.5">
              <span className="text-xs font-semibold text-[var(--color-text-muted)]">Período</span>
              <RadioGroup
                name="periodo-tipo"
                options={[
                  { value: "mes", label: gerarPor === "estagiarios" ? "Padrão (21 a 20)" : "Mês inteiro" },
                  { value: "intervalo", label: "Intervalo de dias" },
                ]}
                value={periodoTipo}
                onChange={setPeriodoTipo}
              />
            </div>
          )}

          {canWrite && intervalo && (
            <>
              <label className={`w-24 ${FIELD_LABEL}`}>
                <span>Do dia</span>
                <div className={FIELD_WRAP}>
                  <select
                    value={diaInicio}
                    onChange={(event) => setDiaInicio(Number(event.target.value))}
                    className={FIELD_INPUT}
                  >
                    {Array.from({ length: diaFim }, (_, i) => i + 1).map((d) => (
                      <option key={d} value={d}>
                        {pad2(d)}
                      </option>
                    ))}
                  </select>
                </div>
              </label>

              <label className={`w-24 ${FIELD_LABEL}`}>
                <span>Até o dia</span>
                <div className={FIELD_WRAP}>
                  <select value={diaFim} onChange={(event) => setDiaFim(Number(event.target.value))} className={FIELD_INPUT}>
                    {Array.from({ length: ultimoDia - diaInicio + 1 }, (_, i) => diaInicio + i).map((d) => (
                      <option key={d} value={d}>
                        {pad2(d)}
                      </option>
                    ))}
                  </select>
                </div>
              </label>
            </>
          )}

          {canWrite && (
            <div className="flex flex-col gap-1.5">
              <span className="text-xs font-semibold text-[var(--color-text-muted)]">Gerar por</span>
              <RadioGroup name="gerar-por" options={GERAR_POR_OPTIONS} value={gerarPor} onChange={setGerarPor} />
            </div>
          )}
        </div>

        {canWrite && intervalo && (
          <p className="mt-3 text-xs text-[var(--color-text-muted)]">
            A folha será gerada de {pad2(diaInicio)}/{pad2(month)} a {pad2(diaFim)}/{pad2(month)}/{year} (
            {diaFim - diaInicio + 1} dia{diaFim - diaInicio === 0 ? "" : "s"}).
            {gerarPor === "estagiarios" && " Para estagiários, o intervalo substitui o período padrão de 21 a 20."}
          </p>
        )}
      </Card>

      <Card
        title="Lotes de frequência gerados"
        description="Pacotes ZIP por setor já gerados — download disponível para qualquer usuário."
      >
        {zipLoading ? (
          <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
            <Loader2 size={18} className="animate-spin" />
            Carregando...
          </div>
        ) : zipItems.length === 0 ? (
          <p className={PLACEHOLDER_TEXT}>Nenhum lote gerado ainda.</p>
        ) : (
          <>
            <div className="flex flex-col gap-1">
              {zipItems.map((item) => (
                <div
                  key={item.id}
                  className="flex items-center gap-4 border-b border-[var(--color-border-light)] py-3 last:border-b-0 max-sm:flex-wrap"
                >
                  <div className="flex min-w-0 flex-1 flex-col gap-0.5">
                    <span className="text-sm font-semibold text-[var(--color-text-h)]">{item.nome || item.setor}</span>
                    <span className="text-xs text-[var(--color-text-muted)]">
                      {item.setor} · {item.mes}/{item.ano} · gerado em {new Date(item.created_at).toLocaleString("pt-BR")}
                    </span>
                  </div>
                  <Button
                    variant="secondary"
                    icon={downloadingId === `z-${item.id}` ? Loader2 : Download}
                    disabled={downloadingId === `z-${item.id}`}
                    onClick={() => handleDownloadZip(item)}
                  >
                    Baixar ZIP
                  </Button>
                </div>
              ))}
            </div>

            <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
              <span className="text-xs text-[var(--color-text-muted)]">
                {zipTotal} lote{zipTotal === 1 ? "" : "s"} · página {zipPage} de {zipTotalPages}
              </span>
              <Pagination page={zipPage} totalPages={zipTotalPages} onChange={(next) => setZipOffset((next - 1) * ZIP_LIMIT)} />
            </div>
          </>
        )}
      </Card>

      {canWrite && (
        <Card
          title={gerarPor === "setores" ? "Setores" : gerarPor === "servidores" ? "Servidores" : "Estagiários"}
          description={
            gerarPor === "setores"
              ? "Selecione os setores para os quais deseja gerar a frequência (empacotada em ZIP)."
              : gerarPor === "servidores"
                ? "Selecione os servidores para os quais deseja gerar a frequência individual (PDF)."
                : "Selecione os estagiários para os quais deseja gerar a frequência individual (PDF)."
          }
          actions={
            <div className="flex items-center gap-3">
              {selectedCount > 0 && (
                <button
                  type="button"
                  onClick={clearSelection}
                  className="inline-flex items-center gap-1 border-0 bg-transparent p-0 text-xs font-semibold text-[var(--color-text-muted)] transition-colors hover:text-[var(--color-text-h)]"
                >
                  <X size={13} />
                  Limpar seleção
                </button>
              )}
              <span className="text-xs font-semibold text-[var(--color-text-muted)]">
                {selectedCount} selecionado{selectedCount === 1 ? "" : "s"}
              </span>
              <Button variant="primary" icon={generating ? Loader2 : FileDown} onClick={handleGenerate} disabled={generating}>
                {generating ? "Gerando..." : "Gerar Frequência"}
              </Button>
            </div>
          }
        >
          {(gerarPor === "estagiarios" ? loadingEstagiarios : loadingFuncionarios) ? (
            <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
              <Loader2 size={18} className="animate-spin" />
              Carregando...
            </div>
          ) : gerarPor === "setores" ? (
            lotacoes.length === 0 ? (
              <p className={PLACEHOLDER_TEXT}>Nenhum setor cadastrado ainda.</p>
            ) : (
              <div className="flex flex-col gap-3">
                <div className={`max-w-sm ${FIELD_WRAP}`}>
                  <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
                  <input
                    type="text"
                    placeholder="Buscar setor..."
                    value={sectorSearch}
                    onChange={(event) => setSectorSearch(event.target.value)}
                    className={FIELD_INPUT}
                  />
                </div>

                {filteredLotacoes.length === 0 ? (
                  <p className={PLACEHOLDER_TEXT}>Nenhum setor encontrado.</p>
                ) : (
                  <>
                    <div className="overflow-hidden rounded-xl border border-[var(--color-border-light)]">
                      <div className="grid grid-cols-[40px_1fr_140px] items-center gap-3 bg-[var(--color-surface-alt)] px-4 py-2.5 text-xs font-semibold tracking-wide text-[var(--color-text-muted)] uppercase">
                        <Checkbox checked={allSectorsSelected} onChange={toggleAllSectors} ariaLabel="Selecionar todos os setores" />
                        <span>Lotação</span>
                        <span>Funcionários ativos</span>
                      </div>
                      {pagedLotacoes.map(({ setorId, nome, count }) => (
                        <SectorRow
                          key={setorId}
                          setorId={setorId}
                          nome={nome}
                          count={count}
                          checked={selectedSectors.has(setorId)}
                          onToggle={toggleSector}
                        />
                      ))}
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-3">
                      <span className="text-xs text-[var(--color-text-muted)]">
                        {filteredLotacoes.length} setor{filteredLotacoes.length === 1 ? "" : "es"} · página {sectorPage} de{" "}
                        {sectorTotalPages}
                      </span>
                      <Pagination
                        page={sectorPage}
                        totalPages={sectorTotalPages}
                        onChange={(next) => setSectorOffset((next - 1) * PAGE_LIMIT)}
                      />
                    </div>
                  </>
                )}
              </div>
            )
          ) : gerarPor === "servidores" ? (
            <div className="flex flex-col gap-3">
              <div className={`max-w-sm ${FIELD_WRAP}`}>
                <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
                <input
                  type="text"
                  placeholder="Buscar por nome..."
                  value={employeeSearch}
                  onChange={(event) => setEmployeeSearch(event.target.value)}
                  className={FIELD_INPUT}
                />
              </div>

              {filteredFuncionarios.length === 0 ? (
                <p className={PLACEHOLDER_TEXT}>Nenhum servidor ativo encontrado.</p>
              ) : (
                <>
                  <div className="overflow-hidden rounded-xl border border-[var(--color-border-light)]">
                    <div className="grid grid-cols-[40px_1.4fr_1fr_1fr_100px] items-center gap-3 bg-[var(--color-surface-alt)] px-4 py-2.5 text-xs font-semibold tracking-wide text-[var(--color-text-muted)] uppercase">
                      <Checkbox
                        checked={allEmployeesSelected}
                        onChange={toggleAllEmployees}
                        ariaLabel="Selecionar todos os servidores"
                      />
                      <span>Nome</span>
                      <span>Cargo</span>
                      <span>Lotação</span>
                      <span></span>
                    </div>
                    {pagedFuncionarios.map((funcionario) => (
                      <EmployeeRow
                        key={funcionario.id}
                        funcionario={funcionario}
                        checked={selectedEmployees.has(funcionario.id)}
                        onToggle={toggleEmployee}
                        isDownloading={downloadingId === `f-${funcionario.id}`}
                        onDownload={handleDownloadFuncionario}
                      />
                    ))}
                  </div>

                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <span className="text-xs text-[var(--color-text-muted)]">
                      {filteredFuncionarios.length} servidor{filteredFuncionarios.length === 1 ? "" : "es"} · página{" "}
                      {employeePage} de {employeeTotalPages}
                    </span>
                    <Pagination
                      page={employeePage}
                      totalPages={employeeTotalPages}
                      onChange={(next) => setEmployeeOffset((next - 1) * PAGE_LIMIT)}
                    />
                  </div>
                </>
              )}
            </div>
          ) : (
            <div className="flex flex-col gap-3">
              <div className={`max-w-sm ${FIELD_WRAP}`}>
                <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
                <input
                  type="text"
                  placeholder="Buscar por nome..."
                  value={internSearch}
                  onChange={(event) => setInternSearch(event.target.value)}
                  className={FIELD_INPUT}
                />
              </div>

              {filteredEstagiarios.length === 0 ? (
                <p className={PLACEHOLDER_TEXT}>Nenhum estagiário ativo encontrado.</p>
              ) : (
                <>
                  <div className="overflow-hidden rounded-xl border border-[var(--color-border-light)]">
                    <div className="grid grid-cols-[40px_1.4fr_1fr_1fr_100px] items-center gap-3 bg-[var(--color-surface-alt)] px-4 py-2.5 text-xs font-semibold tracking-wide text-[var(--color-text-muted)] uppercase">
                      <Checkbox
                        checked={allInternsSelected}
                        onChange={toggleAllInterns}
                        ariaLabel="Selecionar todos os estagiários"
                      />
                      <span>Nome</span>
                      <span>Cargo</span>
                      <span>Lotação</span>
                      <span></span>
                    </div>
                    {pagedEstagiarios.map((estagiario) => (
                      <EmployeeRow
                        key={estagiario.id}
                        funcionario={estagiario}
                        checked={selectedInterns.has(estagiario.id)}
                        onToggle={toggleIntern}
                        isDownloading={downloadingId === `e-${estagiario.id}`}
                        onDownload={handleDownloadEstagiario}
                      />
                    ))}
                  </div>

                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <span className="text-xs text-[var(--color-text-muted)]">
                      {filteredEstagiarios.length} estagiário{filteredEstagiarios.length === 1 ? "" : "s"} · página{" "}
                      {internPage} de {internTotalPages}
                    </span>
                    <Pagination
                      page={internPage}
                      totalPages={internTotalPages}
                      onChange={(next) => setInternOffset((next - 1) * PAGE_LIMIT)}
                    />
                  </div>
                </>
              )}
            </div>
          )}
        </Card>
      )}
    </div>
  )
}
