import { useCallback, useEffect, useRef, useState } from "react"
import { toast } from "sonner"
import { FileText, Loader2, Plus, RefreshCw, RotateCcw, Search, UserX, X } from "lucide-react"
import { Card } from "../components/ui/Card"
import { Button } from "../components/ui/Button"
import { RadioGroup } from "../components/ui/RadioGroup"
import { Pagination } from "../components/ui/Pagination"
import { InternFormModal } from "../components/interns/InternFormModal"
import { InternRecordModal } from "../components/interns/InternRecordModal"
import { ConfirmModal } from "../components/ui/ConfirmModal"
import { useAuth } from "../context/AuthContext"
import { estagiariosApi } from "../lib/estagiariosApi"
import { setoresApi } from "../lib/setoresApi"
import { STATUS_BADGE, STATUS_BADGE_SUCCESS, STATUS_BADGE_DANGER, FIELD_WRAP, FIELD_INPUT, PLACEHOLDER_TEXT, AVATAR_CHIP } from "../styles/uiClasses"

const STATUS_OPTIONS = [
  { value: "", label: "Todos" },
  { value: "ativo", label: "Ativo" },
  { value: "desligado", label: "Desligado" },
]

const STATUS_BADGE_CLASS = { ativo: STATUS_BADGE_SUCCESS, desligado: STATUS_BADGE_DANGER }
const STATUS_LABEL = { ativo: "Ativo", desligado: "Desligado" }

const DEFAULT_FILTERS = { nome: "", status: "", setor_id: "" }
const LIMIT = 24
const SEARCH_DEBOUNCE_MS = 300

function initials(name) {
  return (name || "")
    .split(" ")
    .map((part) => part[0])
    .slice(0, 2)
    .join("")
    .toUpperCase()
}

export function Estagiarios() {
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"

  const [filters, setFilters] = useState(DEFAULT_FILTERS)
  const [nomeInput, setNomeInput] = useState("")
  const [offset, setOffset] = useState(0)

  const [items, setItems] = useState([])
  const [total, setTotal] = useState(0)
  const [loading, setLoading] = useState(true)
  const [fetching, setFetching] = useState(false)
  const hasLoadedOnce = useRef(false)

  const [modalOpen, setModalOpen] = useState(false)
  const [editingEstagiario, setEditingEstagiario] = useState(null)
  const [recordEstagiario, setRecordEstagiario] = useState(null)
  const [pendingDesligar, setPendingDesligar] = useState(null)
  const [desligando, setDesligando] = useState(false)

  useEffect(() => {
    const timer = setTimeout(() => {
      setOffset(0)
      setFilters((f) => ({ ...f, nome: nomeInput.trim() }))
    }, SEARCH_DEBOUNCE_MS)
    return () => clearTimeout(timer)
  }, [nomeInput])

  const fetchEstagiarios = useCallback(async () => {
    setFetching(true)
    try {
      const data = await estagiariosApi.list({
        nome: filters.nome || undefined,
        status: filters.status || undefined,
        setor_id: filters.setor_id || undefined,
        incluir_desligados: filters.status === "desligado" ? true : undefined,
        limit: LIMIT,
        offset,
      })
      setItems(data?.items ?? [])
      setTotal(data?.total ?? 0)
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar os estagiários.")
    } finally {
      setFetching(false)
      setLoading(false)
      hasLoadedOnce.current = true
    }
  }, [filters, offset])

  useEffect(() => {
    fetchEstagiarios()
  }, [fetchEstagiarios])

  const [setores, setSetores] = useState([])
  useEffect(() => {
    setoresApi
      .list(true)
      .then((data) => setSetores(data ?? []))
      .catch((error) => toast.error(error.message || "Não foi possível carregar os setores."))
  }, [])

  const hasActiveFilters = filters.nome !== "" || filters.status !== "" || filters.setor_id !== ""

  function clearFilters() {
    setNomeInput("")
    setFilters(DEFAULT_FILTERS)
    setOffset(0)
  }

  function handleOpenCreate() {
    setEditingEstagiario(null)
    setModalOpen(true)
  }

  function handleOpenEdit(estagiario) {
    setEditingEstagiario(estagiario)
    setModalOpen(true)
  }

  async function handleRestore(estagiario) {
    try {
      await estagiariosApi.restore(estagiario.id)
      toast.success(`${estagiario.nome} restaurado(a) com sucesso.`)
      fetchEstagiarios()
    } catch (error) {
      toast.error(error.message || "Não foi possível atualizar o estagiário.")
    }
  }

  async function confirmDesligar() {
    if (!pendingDesligar) return
    setDesligando(true)
    try {
      await estagiariosApi.remove(pendingDesligar.id)
      toast.success(`${pendingDesligar.nome} desligado(a) com sucesso.`)
      setPendingDesligar(null)
      fetchEstagiarios()
    } catch (error) {
      toast.error(error.message || "Não foi possível atualizar o estagiário.")
    } finally {
      setDesligando(false)
    }
  }

  const page = Math.floor(offset / LIMIT) + 1
  const totalPages = Math.max(1, Math.ceil(total / LIMIT))

  return (
    <>
      <Card
        title="Estagiários"
        description="Cadastro e listagem dos estagiários da secretaria."
        actions={
          canWrite ? (
            <Button variant="primary" icon={Plus} onClick={handleOpenCreate}>
              Novo Estagiário
            </Button>
          ) : null
        }
      >
        <div className="mb-5 flex flex-col gap-4 rounded-2xl border border-[var(--color-border-light)] bg-[var(--color-surface-alt)] p-4">
          <div className="flex flex-wrap gap-3">
            <div className={`min-w-[220px] flex-1 ${FIELD_WRAP}`}>
              {fetching && !loading ? (
                <Loader2 size={16} className="flex-shrink-0 animate-spin text-[var(--color-text-muted)]" />
              ) : (
                <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
              )}
              <input
                type="text"
                placeholder="Buscar por nome..."
                value={nomeInput}
                onChange={(event) => setNomeInput(event.target.value)}
                className={FIELD_INPUT}
              />
            </div>

            <div className={`w-full sm:w-64 ${FIELD_WRAP}`}>
              <select
                value={filters.setor_id}
                onChange={(event) => {
                  setOffset(0)
                  setFilters((f) => ({ ...f, setor_id: event.target.value }))
                }}
                className={FIELD_INPUT}
              >
                <option value="">Todas as lotações</option>
                {setores.map((setor) => (
                  <option key={setor.id} value={setor.id}>
                    {setor.nome}
                  </option>
                ))}
              </select>
            </div>

            {hasActiveFilters && (
              <Button type="button" variant="ghost" icon={X} onClick={clearFilters} className="flex-shrink-0">
                Limpar filtros
              </Button>
            )}
          </div>

          <div className="flex items-center gap-2.5">
            <span className="text-xs font-semibold text-[var(--color-text-muted)]">Status</span>
            <RadioGroup
              name="status-filter"
              options={STATUS_OPTIONS}
              value={filters.status}
              onChange={(value) => {
                setOffset(0)
                setFilters((f) => ({ ...f, status: value }))
              }}
            />
          </div>
        </div>

        {loading ? (
          <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
            <Loader2 size={18} className="animate-spin" />
            Carregando estagiários...
          </div>
        ) : items.length === 0 ? (
          <p className={PLACEHOLDER_TEXT}>Nenhum estagiário encontrado com os filtros selecionados.</p>
        ) : (
          <>
            <div
              className={`grid grid-cols-1 gap-4 transition-opacity duration-150 sm:grid-cols-2 lg:grid-cols-3 ${
                fetching ? "opacity-50" : "opacity-100"
              }`}
            >
              {items.map((estagiario) => {
                const isDesligado = estagiario.status === "desligado"

                return (
                  <div
                    key={estagiario.id}
                    className={`flex flex-col gap-3.5 rounded-2xl border border-[var(--color-border-light)] bg-[var(--color-surface-alt)] p-4 transition-all duration-200 hover:-translate-y-0.5 hover:shadow-[var(--shadow-card)] ${
                      isDesligado ? "opacity-60" : ""
                    }`}
                  >
                    <div className="flex items-center gap-2.5">
                      <span className={`h-[38px] w-[38px] text-[13px] ${AVATAR_CHIP}`}>{initials(estagiario.nome)}</span>
                      <div className="flex min-w-0 flex-1 flex-col leading-tight">
                        <span className="truncate text-sm font-bold text-[var(--color-text-h)]">{estagiario.nome}</span>
                        <span className="truncate text-xs text-[var(--color-text-muted)]">
                          {estagiario.curso || "Sem curso"}
                          {estagiario.secretaria_lotacao ? ` · ${estagiario.secretaria_lotacao}` : ""}
                        </span>
                      </div>
                      <span className={`${STATUS_BADGE} ${STATUS_BADGE_CLASS[estagiario.status] ?? STATUS_BADGE_SUCCESS}`}>
                        {STATUS_LABEL[estagiario.status] ?? estagiario.status}
                      </span>
                    </div>

                    <div className={`grid gap-2 ${canWrite ? "grid-cols-3" : "grid-cols-1"}`}>
                      <Button
                        variant="secondary"
                        icon={FileText}
                        className="justify-center px-2 py-[7px] text-[12.5px]"
                        onClick={() => setRecordEstagiario(estagiario)}
                      >
                        Ficha
                      </Button>
                      {canWrite && (
                        <>
                          <Button
                            variant="secondary"
                            icon={RefreshCw}
                            className="justify-center px-2 py-[7px] text-[12.5px]"
                            onClick={() => handleOpenEdit(estagiario)}
                          >
                            Editar
                          </Button>
                          <Button
                            variant={isDesligado ? "secondary" : "danger"}
                            icon={isDesligado ? RotateCcw : UserX}
                            className="justify-center px-2 py-[7px] text-[12.5px]"
                            onClick={() => (isDesligado ? handleRestore(estagiario) : setPendingDesligar(estagiario))}
                          >
                            {isDesligado ? "Restaurar" : "Desligar"}
                          </Button>
                        </>
                      )}
                    </div>
                  </div>
                )
              })}
            </div>

            <div className="mt-5 flex flex-wrap items-center justify-between gap-3">
              <span className="text-xs text-[var(--color-text-muted)]">
                {total} estagiário{total === 1 ? "" : "s"} · página {page} de {totalPages}
              </span>
              <Pagination page={page} totalPages={totalPages} onChange={(next) => setOffset((next - 1) * LIMIT)} />
            </div>
          </>
        )}
      </Card>

      <InternFormModal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        estagiario={editingEstagiario}
        onSuccess={fetchEstagiarios}
      />
      <InternRecordModal estagiario={recordEstagiario} onClose={() => setRecordEstagiario(null)} />
      <ConfirmModal
        open={Boolean(pendingDesligar)}
        onClose={() => setPendingDesligar(null)}
        onConfirm={confirmDesligar}
        title="Desligar estagiário"
        description={
          <>
            Tem certeza que deseja desligar <strong className="text-[var(--color-text-h)]">{pendingDesligar?.nome}</strong>?
            O status será alterado para "Desligado".
          </>
        }
        confirmLabel="Desligar"
        variant="danger"
        loading={desligando}
      />
    </>
  )
}
