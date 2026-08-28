import { useCallback, useEffect, useMemo, useState } from "react"
import { toast } from "sonner"
import { Loader2, Pencil, Plus, RotateCcw, Search, Trash2 } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Button } from "../../components/ui/Button"
import { Modal } from "../../components/ui/Modal"
import { Switch } from "../../components/ui/Switch"
import { useAuth } from "../../context/AuthContext"
import { setoresApi } from "../../lib/setoresApi"
import { funcionariosApi } from "../../lib/funcionariosApi"
import { estagiariosApi } from "../../lib/estagiariosApi"
import {
  FIELD_LABEL,
  FIELD_WRAP,
  FIELD_INPUT,
  PLACEHOLDER_TEXT,
  STATUS_BADGE,
  STATUS_BADGE_SUCCESS,
  STATUS_BADGE_WARNING,
  STATUS_BADGE_INFO,
  AVATAR_CHIP,
} from "../../styles/uiClasses"

function initials(name) {
  return (name || "")
    .split(" ")
    .map((part) => part[0])
    .slice(0, 2)
    .join("")
    .toUpperCase()
}

function SetorEditModal({ setor, setores, onClose, onSuccess }) {
  const [nome, setNome] = useState("")
  const [ativo, setAtivo] = useState(true)
  const [setorPaiId, setSetorPaiId] = useState("")
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (setor) {
      setNome(setor.nome)
      setAtivo(setor.ativo)
      setSetorPaiId(setor.setor_pai_id != null ? String(setor.setor_pai_id) : "")
    }
  }, [setor])

  // Um setor não pode ser pai de si mesmo (o backend também recusa, ver
  // SetorHandler.Update) — filtra da lista de opções antes de chegar a
  // esse erro.
  const opcoesSetorPai = (setores ?? []).filter((s) => s.id !== setor?.id)

  async function handleSubmit(event) {
    event.preventDefault()
    if (!nome.trim()) {
      toast.error("Informe o nome do setor.")
      return
    }
    setLoading(true)
    try {
      await setoresApi.update(setor.id, {
        nome: nome.trim(),
        ativo,
        setor_pai_id: setorPaiId === "" ? null : Number(setorPaiId),
      })
      toast.success(`Setor ${nome.trim()} atualizado.`)
      onSuccess?.()
      onClose()
    } catch (error) {
      toast.error(error.message || "Não foi possível atualizar o setor.")
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal open={Boolean(setor)} onClose={onClose} title="Editar setor">
      {setor && (
        <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
          <label className={FIELD_LABEL}>
            <span>Nome</span>
            <div className={FIELD_WRAP}>
              <input type="text" value={nome} onChange={(event) => setNome(event.target.value)} className={FIELD_INPUT} />
            </div>
          </label>
          <label className={FIELD_LABEL}>
            <span>Setor pai (Executiva/Pasta)</span>
            <div className={FIELD_WRAP}>
              <select value={setorPaiId} onChange={(event) => setSetorPaiId(event.target.value)} className={FIELD_INPUT}>
                <option value="">Nenhum (é um setor de topo)</option>
                {opcoesSetorPai.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.nome}
                  </option>
                ))}
              </select>
            </div>
          </label>
          <p className="-mt-2 text-xs text-[var(--color-text-muted)]">
            Usado na Ficha Funcional: o campo "Executiva/Pasta" mostra o setor no topo dessa cadeia (ex.: GTI → DEADM →
            SECEX exibe "SECEX").
          </p>
          <div className="flex items-center justify-between rounded-2xl border border-[var(--color-border)] bg-[var(--color-surface-alt)] px-3.5 py-3">
            <div className="flex flex-col">
              <span className="text-sm font-semibold text-[var(--color-text-h)]">Setor ativo</span>
              <span className="text-xs text-[var(--color-text-muted)]">Inativo não aparece pra novas atribuições.</span>
            </div>
            <Switch checked={ativo} onChange={setAtivo} />
          </div>
          <div className="mt-1 flex justify-end gap-2">
            <Button type="button" variant="ghost" onClick={onClose} disabled={loading}>
              Cancelar
            </Button>
            <Button type="submit" variant="primary" disabled={loading}>
              {loading ? "Salvando..." : "Salvar alterações"}
            </Button>
          </div>
        </form>
      )}
    </Modal>
  )
}

export function Setores() {
  const { user } = useAuth()
  const canWrite = user?.role === "admin" || user?.role === "rh"

  const [setores, setSetores] = useState([])
  const [loadingSetores, setLoadingSetores] = useState(true)
  const [funcionarios, setFuncionarios] = useState([])
  const [estagiarios, setEstagiarios] = useState([])
  const [loadingPessoas, setLoadingPessoas] = useState(true)

  const [newSector, setNewSector] = useState("")
  const [creating, setCreating] = useState(false)
  const [search, setSearch] = useState("")
  const [activeSetorId, setActiveSetorId] = useState(null)
  const [editingSetor, setEditingSetor] = useState(null)
  const [togglingId, setTogglingId] = useState(null)

  const fetchSetores = useCallback(async () => {
    setLoadingSetores(true)
    try {
      const data = await setoresApi.list()
      setSetores(data ?? [])
      setActiveSetorId((current) => current ?? data?.[0]?.id ?? null)
    } catch (error) {
      toast.error(error.message || "Não foi possível carregar os setores.")
    } finally {
      setLoadingSetores(false)
    }
  }, [])

  useEffect(() => {
    fetchSetores()
  }, [fetchSetores])

  useEffect(() => {
    // Contagem e listagem de membros por setor precisam do conjunto
    // inteiro de ativos. O backend limita cada página a 200 (e pedir
    // acima disso cai pro padrão de 50), então percorremos as páginas
    // até completar o total — senão só os ~50 primeiros nomes aparecem.
    async function listarTodos(apiList) {
      const PAGINA = 200
      let offset = 0
      let todos = []
      for (;;) {
        const data = await apiList({ status: "ativo", limit: PAGINA, offset })
        const items = data?.items ?? []
        todos = todos.concat(items)
        const total = data?.total ?? todos.length
        if (items.length === 0 || todos.length >= total) break
        offset += PAGINA
      }
      return todos
    }

    Promise.all([listarTodos(funcionariosApi.list), listarTodos(estagiariosApi.list)])
      .then(([f, e]) => {
        setFuncionarios(f)
        setEstagiarios(e)
      })
      .catch((error) => toast.error(error.message || "Não foi possível carregar os membros dos setores."))
      .finally(() => setLoadingPessoas(false))
  }, [])

  // Funcionários e estagiários já têm o mesmo shape de `setor_id`/`nome`/
  // `cargo` — junta os dois numa lista só de "membros do setor", marcando
  // a origem só pra exibir o rótulo "Estagiário" (funcionário fica implícito).
  const pessoas = useMemo(
    () => [
      ...funcionarios.map((f) => ({ ...f, tipo: "funcionario" })),
      ...estagiarios.map((e) => ({ ...e, tipo: "estagiario" })),
    ],
    [funcionarios, estagiarios],
  )

  const countBySetor = useMemo(() => {
    const map = new Map()
    pessoas.forEach((p) => {
      if (p.setor_id == null) return
      map.set(p.setor_id, (map.get(p.setor_id) ?? 0) + 1)
    })
    return map
  }, [pessoas])

  const pessoasNoSetorAtivo = useMemo(
    () => pessoas.filter((p) => p.setor_id === activeSetorId).sort((a, b) => a.nome.localeCompare(b.nome)),
    [pessoas, activeSetorId],
  )

  const activeSetor = setores.find((s) => s.id === activeSetorId)

  const filteredSetores = useMemo(() => {
    const term = search.trim().toLowerCase()
    if (!term) return setores
    return setores.filter((setor) => setor.nome.toLowerCase().includes(term))
  }, [setores, search])

  async function handleAddSector(event) {
    event.preventDefault()
    const name = newSector.trim()
    if (!name) {
      toast.error("Informe o nome do setor.")
      return
    }
    setCreating(true)
    try {
      const data = await setoresApi.create({ nome: name })
      toast.success(`Setor ${name} cadastrado com sucesso.`)
      setNewSector("")
      await fetchSetores()
      if (data?.id) setActiveSetorId(data.id)
    } catch (error) {
      toast.error(error.message || "Não foi possível cadastrar o setor.")
    } finally {
      setCreating(false)
    }
  }

  // Não existe DELETE de setor no backend — "apagar" um setor é desativá-lo
  // (ativo:false), que já bloqueia novas atribuições sem quebrar quem já
  // está nele (ver setoresApi.js/API.md). O ícone de lixeira alterna esse
  // estado; se o setor já estiver inativo, vira "reativar".
  async function handleToggleAtivo(setor, event) {
    event.stopPropagation()
    setTogglingId(setor.id)
    try {
      await setoresApi.update(setor.id, { nome: setor.nome, ativo: !setor.ativo })
      toast.success(setor.ativo ? `Setor ${setor.nome} desativado.` : `Setor ${setor.nome} reativado.`)
      await fetchSetores()
    } catch (error) {
      toast.error(error.message || "Não foi possível atualizar o setor.")
    } finally {
      setTogglingId(null)
    }
  }

  const loading = loadingSetores || loadingPessoas

  return (
    <Card title="Gerenciamento de Setores" description="Cadastre e organize os setores da secretaria.">
      {canWrite && (
        <form onSubmit={handleAddSector} className="mb-5 flex gap-2">
          <div className={`flex-1 ${FIELD_WRAP}`}>
            <input
              type="text"
              placeholder="Nome do novo setor (ex: SEDCA/UIP)"
              value={newSector}
              onChange={(event) => setNewSector(event.target.value)}
              className={FIELD_INPUT}
            />
          </div>
          <Button type="submit" variant="primary" icon={Plus} disabled={creating} aria-label="Cadastrar setor">
            {creating ? "Adicionando..." : "Adicionar"}
          </Button>
        </form>
      )}

      {loading ? (
        <div className="flex items-center justify-center gap-2 py-10 text-[var(--color-text-muted)]">
          <Loader2 size={18} className="animate-spin" />
          Carregando...
        </div>
      ) : setores.length === 0 ? (
        <p className={PLACEHOLDER_TEXT}>Nenhum setor cadastrado ainda.</p>
      ) : (
        <div className="flex flex-col gap-5 sm:flex-row">
          <div className="flex flex-shrink-0 flex-col gap-2 sm:w-72">
            <div className={FIELD_WRAP}>
              <Search size={16} className="flex-shrink-0 text-[var(--color-text-muted)]" />
              <input
                type="text"
                placeholder="Buscar setor..."
                value={search}
                onChange={(event) => setSearch(event.target.value)}
                className={FIELD_INPUT}
              />
            </div>

            {/* min-h-0 é essencial aqui pelo mesmo motivo do <main> em
                MainLayout.jsx: sem ele, um flex item com overflow-y-auto não
                rola internamente — ele cresce pra caber a lista inteira e
                empurra a página. Altura em min(420px, 45vh) em vez de fixa:
                este card não participa de um layout de viewport cheio, então
                precisa de um teto explícito pra decidir quando rolar, mas um
                valor 100% fixo estoura em janelas mais baixas — o vh garante
                que sobre espaço pro resto do card (busca, cabeçalho, form)
                sem a página inteira precisar rolar. overscroll-contain trava
                o scroll aqui dentro assim que a lista chega no fim — sem
                isso, o scroll "encadeia" pro <main> por baixo (mesmo bug do
                MainLayout.jsx, só que de dentro pra fora): a lista pequena
                termina de rolar e o resto da PÁGINA continua rolando junto,
                expondo espaço vazio (o fundo escuro/azulado do tema) abaixo
                do card, que é exatamente o bug relatado. */}
            <div className="flex h-[min(420px,45vh)] min-h-0 flex-col gap-1 overflow-y-auto overscroll-contain pr-1">
              {filteredSetores.length === 0 ? (
                <p className={PLACEHOLDER_TEXT}>Nenhum setor encontrado.</p>
              ) : (
                filteredSetores.map((setor) => {
                  const isActive = setor.id === activeSetorId
                  const toggling = togglingId === setor.id

                  return (
                    <div
                      key={setor.id}
                      className={`flex items-center gap-1 rounded-xl transition-colors ${
                        isActive ? "bg-sky-800/10 dark:bg-sky-400/10" : "hover:bg-[var(--color-surface-alt)]"
                      }`}
                    >
                      <button
                        type="button"
                        onClick={() => setActiveSetorId(setor.id)}
                        className="flex min-w-0 flex-1 items-center gap-2 border-0 bg-transparent py-2.5 pl-3 text-left"
                      >
                        <span
                          className={`min-w-0 flex-1 truncate text-sm font-semibold ${
                            isActive ? "text-sky-800 dark:text-sky-400" : "text-[var(--color-text-h)]"
                          } ${setor.ativo ? "" : "opacity-60"}`}
                        >
                          {setor.nome}
                        </span>
                        {!setor.ativo && (
                          <span className={`${STATUS_BADGE} ${STATUS_BADGE_WARNING} flex-shrink-0`}>Inativo</span>
                        )}
                        <span className="flex-shrink-0 text-xs font-semibold text-[var(--color-text-muted)]">
                          {countBySetor.get(setor.id) ?? 0}
                        </span>
                      </button>
                      {canWrite && (
                        <div className="flex flex-shrink-0 items-center gap-0.5 pr-1.5">
                          <button
                            type="button"
                            onClick={() => setEditingSetor(setor)}
                            className="flex items-center rounded-lg border-0 bg-transparent p-1.5 text-[var(--color-text-muted)] transition-colors hover:text-[var(--color-text-h)]"
                            aria-label={`Editar ${setor.nome}`}
                            title="Editar"
                          >
                            <Pencil size={14} />
                          </button>
                          <button
                            type="button"
                            onClick={(event) => handleToggleAtivo(setor, event)}
                            disabled={toggling}
                            className="flex items-center rounded-lg border-0 bg-transparent p-1.5 text-[var(--color-text-muted)] transition-colors hover:text-rose-500"
                            aria-label={setor.ativo ? `Desativar ${setor.nome}` : `Reativar ${setor.nome}`}
                            title={setor.ativo ? "Desativar (apagar)" : "Reativar"}
                          >
                            {toggling ? (
                              <Loader2 size={14} className="animate-spin" />
                            ) : setor.ativo ? (
                              <Trash2 size={14} />
                            ) : (
                              <RotateCcw size={14} />
                            )}
                          </button>
                        </div>
                      )}
                    </div>
                  )
                })
              )}
            </div>
          </div>

          <div className="min-w-0 flex-1 border-t border-[var(--color-border-light)] pt-4 sm:border-t-0 sm:border-l sm:pt-0 sm:pl-5">
            <div className="mb-3 flex items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <h3 className="font-heading text-sm font-bold text-[var(--color-text-h)]">{activeSetor?.nome}</h3>
                <span className={`${STATUS_BADGE} ${activeSetor?.ativo ? STATUS_BADGE_SUCCESS : STATUS_BADGE_WARNING}`}>
                  {activeSetor?.ativo ? "Ativo" : "Inativo"}
                </span>
              </div>
              <span className="text-xs font-semibold text-[var(--color-text-muted)]">
                {pessoasNoSetorAtivo.length} pessoa{pessoasNoSetorAtivo.length === 1 ? "" : "s"}
              </span>
            </div>

            <div className="h-[min(420px,45vh)] min-h-0 overflow-y-auto overscroll-contain pr-1">
              {pessoasNoSetorAtivo.length === 0 ? (
                <p className={PLACEHOLDER_TEXT}>Nenhum funcionário ou estagiário ativo neste setor ainda.</p>
              ) : (
                <div className="flex flex-col gap-1">
                  {pessoasNoSetorAtivo.map((pessoa) => (
                    <div
                      key={`${pessoa.tipo}-${pessoa.id}`}
                      className="flex items-center gap-3 rounded-xl px-2 py-2.5 transition-colors hover:bg-[var(--color-surface-alt)]"
                    >
                      <span className={`h-9 w-9 text-[13px] ${AVATAR_CHIP}`}>{initials(pessoa.nome)}</span>
                      <div className="flex min-w-0 flex-1 flex-col leading-tight">
                        <span className="text-sm font-semibold text-[var(--color-text-h)]">{pessoa.nome}</span>
                        <span className="truncate text-xs text-[var(--color-text-muted)]">
                          {pessoa.tipo === "estagiario" ? pessoa.curso || "Sem curso" : pessoa.cargo || "Sem cargo"}
                        </span>
                      </div>
                      {pessoa.tipo === "estagiario" && (
                        <span className={`${STATUS_BADGE} ${STATUS_BADGE_INFO} flex-shrink-0`}>Estagiário</span>
                      )}
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </div>
      )}

      <SetorEditModal setor={editingSetor} setores={setores} onClose={() => setEditingSetor(null)} onSuccess={fetchSetores} />
    </Card>
  )
}
