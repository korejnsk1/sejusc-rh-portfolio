import { useCallback, useEffect, useMemo, useState } from "react"
import { toast } from "sonner"
import { Download, FileDown, Loader2, Search } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { RadioGroup } from "../components/ui/RadioGroup"
import { Checkbox } from "../components/ui/Checkbox"
import { Pagination } from "../components/ui/Pagination"
import { useAuth } from "../context/AuthContext"
import { funcionariosApi } from "../lib/funcionariosApi"
import { setoresApi } from "../lib/setoresApi"
import { frequenciaApi } from "../lib/frequenciaApi"
import { saveBlob } from "../lib/api"
import { FIELD_LABEL, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT } from "../styles/uiClasses"

const GERAR_POR_OPTIONS = [
  { value: "setores", label: "Setores" },
  { value: "servidores", label: "Servidores" },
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

const CURRENT_YEAR = new Date().getFullYear()
const YEAR_OPTIONS = [CURRENT_YEAR - 1, CURRENT_YEAR, CURRENT_YEAR + 1]
const ZIP_LIMIT = 5

// Mesmo tamanho de página usado em Funcionarios.jsx/Estagiarios.jsx. Aqui é
// paginação client-side (os dados já vêm inteiros do /funcionarios, porque
// a contagem por setor precisa da lista completa) — mas o motivo é o mesmo:
// sem paginar, a tabela (centenas de linhas sem paginação) fica solta
// dentro do <main>, que é a única área com scroll do app (MainLayout.jsx).
// Isso deixa a página gigante e sujeita a um bug de scroll do Chromium em
// páginas muito longas (documentado em MainLayout.jsx), causando uma
// segunda barra de rolagem "fantasma" e saltos visuais quando o conteúdo
// acima da tabela muda de altura (ex.: recarregar a lista de lotes ao
// gerar frequência).
const PAGE_LIMIT = 24

export function Frequencia() {
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"

  const now = new Date()
  const [year, setYear] = useState(now.getFullYear())
  const [month, setMonth] = useState(now.getMonth() + 1)
  const [gerarPor, setGerarPor] = useState("setores")
  const [sectorSearch, setSectorSearch] = useState("")
  const [search, setSearch] = useState("")
  const [selectedSectors, setSelectedSectors] = useState(new Set())
  const [selectedEmployees, setSelectedEmployees] = useState(new Set())
  const [sectorOffset, setSectorOffset] = useState(0)
  const [employeeOffset, setEmployeeOffset] = useState(0)
  const [generating, setGenerating] = useState(false)
  const [downloadingId, setDownloadingId] = useState(null)

  const [funcionarios, setFuncionarios] = useState([])
  const [loadingFuncionarios, setLoadingFuncionarios] = useState(true)
  const [setoresList, setSetoresList] = useState([])

  useEffect(() => {
    funcionariosApi
      .list({ status: "ativo", limit: 500 })
      .then((data) => setFuncionarios(data?.items ?? []))
      .catch((error) => toast.error(error.message || "Não foi possível carregar os funcionários."))
      .finally(() => setLoadingFuncionarios(false))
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
    const term = search.trim().toLowerCase()
    if (!term) return funcionarios
    return funcionarios.filter((f) => f.nome.toLowerCase().includes(term))
  }, [funcionarios, search])

  // Reseta a página ao mudar a busca — senão dá pra ficar numa página que
  // não existe mais pro resultado filtrado (lista vazia na tela).
  useEffect(() => {
    setSectorOffset(0)
  }, [sectorSearch])

  useEffect(() => {
    setEmployeeOffset(0)
  }, [search])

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

  // "Selecionar todos" continua valendo pra todo o conjunto filtrado (todas
  // as páginas), não só pra página visível — é o que faz sentido pra gerar
  // frequência em lote.
  const allSectorsSelected = filteredLotacoes.length > 0 && selectedSectors.size === filteredLotacoes.length
  const allEmployeesSelected = filteredFuncionarios.length > 0 && selectedEmployees.size === filteredFuncionarios.length

  function toggleSector(setorId) {
    setSelectedSectors((prev) => {
      const next = new Set(prev)
      if (next.has(setorId)) next.delete(setorId)
      else next.add(setorId)
      return next
    })
  }

  function toggleAllSectors() {
    setSelectedSectors(allSectorsSelected ? new Set() : new Set(filteredLotacoes.map((l) => l.setorId)))
  }

  function toggleEmployee(id) {
    setSelectedEmployees((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  function toggleAllEmployees() {
    setSelectedEmployees(allEmployeesSelected ? new Set() : new Set(filteredFuncionarios.map((f) => f.id)))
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
          await frequenciaApi.gerarZip({ ano: year, mes: month, setor_id: setorId })
          ok++
        } catch (error) {
          toast.error(`${nome}: ${error.message || "falha ao gerar"}`)
        }
      }
      setGenerating(false)
      if (ok > 0) toast.success(`${ok} lote(s) de ${MONTHS[month - 1]}/${year} gerado(s) com sucesso.`)
      setSelectedSectors(new Set())
      setZipOffset(0)
      fetchZipList()
    } else {
      if (selectedEmployees.size === 0) {
        toast.error("Selecione ao menos um servidor para gerar.")
        return
      }
      setGenerating(true)
      let ok = 0
      for (const id of selectedEmployees) {
        const funcionario = funcionarios.find((f) => f.id === id)
        try {
          await frequenciaApi.gerarPDF(id, { ano: year, mes: month })
          ok++
        } catch (error) {
          toast.error(`${funcionario?.nome ?? `#${id}`}: ${error.message || "falha ao gerar"}`)
        }
      }
      setGenerating(false)
      if (ok > 0) toast.success(`${ok} folha(s) de ${MONTHS[month - 1]}/${year} gerada(s) com sucesso.`)
      setSelectedEmployees(new Set())
    }
  }

  async function handleDownloadFuncionario(funcionario) {
    setDownloadingId(`f-${funcionario.id}`)
    try {
      const { blob, filename } = await frequenciaApi.baixarPDF(funcionario.id, { ano: year, mes: month })
      saveBlob(blob, filename)
    } catch (error) {
      toast.error(error.message || "Não foi possível baixar a folha.")
    } finally {
      setDownloadingId(null)
    }
  }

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

  const selectedCount = gerarPor === "setores" ? selectedSectors.size : selectedEmployees.size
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
              <span className="text-xs font-semibold text-[var(--color-text-muted)]">Gerar por</span>
              <RadioGroup name="gerar-por" options={GERAR_POR_OPTIONS} value={gerarPor} onChange={setGerarPor} />
            </div>
          )}
        </div>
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
          title={gerarPor === "setores" ? "Setores" : "Servidores"}
          description={
            gerarPor === "setores"
              ? "Selecione os setores para os quais deseja gerar a frequência (empacotada em ZIP)."
              : "Selecione os servidores para os quais deseja gerar a frequência individual (PDF)."
          }
          actions={
            <div className="flex items-center gap-3">
              <span className="text-xs font-semibold text-[var(--color-text-muted)]">
                {selectedCount} selecionado{selectedCount === 1 ? "" : "s"}
              </span>
              <Button variant="primary" icon={generating ? Loader2 : FileDown} onClick={handleGenerate} disabled={generating}>
                {generating ? "Gerando..." : "Gerar Frequência"}
              </Button>
            </div>
          }
        >
          {loadingFuncionarios ? (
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
                        <div
                          key={setorId}
                          className="grid grid-cols-[40px_1fr_140px] items-center gap-3 border-t border-[var(--color-border-light)] px-4 py-3 hover:bg-[var(--color-surface-alt)]"
                        >
                          <Checkbox
                            checked={selectedSectors.has(setorId)}
                            onChange={() => toggleSector(setorId)}
                            ariaLabel={`Selecionar setor ${nome}`}
                          />
                          <span className="truncate text-sm font-semibold text-[var(--color-text-h)]">{nome}</span>
                          <span className="text-sm text-[var(--color-text)]">{count}</span>
                        </div>
                      ))}
                    </div>

                    {sectorTotalPages > 1 && (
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
                    )}
                  </>
                )}
              </div>
            )
          ) : (
            <div className="flex flex-col gap-3">
              <div className={`max-w-sm ${FIELD_WRAP}`}>
                <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
                <input
                  type="text"
                  placeholder="Buscar por nome..."
                  value={search}
                  onChange={(event) => setSearch(event.target.value)}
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
                      <div
                        key={funcionario.id}
                        className="grid grid-cols-[40px_1.4fr_1fr_1fr_100px] items-center gap-3 border-t border-[var(--color-border-light)] px-4 py-3 hover:bg-[var(--color-surface-alt)]"
                      >
                        <Checkbox
                          checked={selectedEmployees.has(funcionario.id)}
                          onChange={() => toggleEmployee(funcionario.id)}
                          ariaLabel={`Selecionar ${funcionario.nome}`}
                        />
                        <span className="truncate text-sm font-semibold text-[var(--color-text-h)]">{funcionario.nome}</span>
                        <span className="truncate text-sm text-[var(--color-text)]">{funcionario.cargo || "—"}</span>
                        <span className="truncate text-sm text-[var(--color-text)]">{funcionario.secretaria_lotacao || "—"}</span>
                        <Button
                          variant="ghost"
                          icon={downloadingId === `f-${funcionario.id}` ? Loader2 : Download}
                          disabled={downloadingId === `f-${funcionario.id}`}
                          onClick={() => handleDownloadFuncionario(funcionario)}
                          aria-label={`Baixar folha de ${funcionario.nome}`}
                        >
                          Baixar
                        </Button>
                      </div>
                    ))}
                  </div>

                  {employeeTotalPages > 1 && (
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
                  )}
                </>
              )}
            </div>
          )}
        </Card>
      )}
    </div>
  )
}
