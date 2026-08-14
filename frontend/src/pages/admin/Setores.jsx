import { useCallback, useEffect, useMemo, useState } from "react"
import { toast } from "sonner"
import { Loader2, Pencil, Plus } from "lucide-react"
import { Card } from "../../components/ui/Card"
import { Button } from "../../components/ui/Button"
import { Modal } from "../../components/ui/Modal"
import { Tabs } from "../../components/ui/Tabs"
import { Switch } from "../../components/ui/Switch"
import { useAuth } from "../../context/AuthContext"
import { setoresApi } from "../../lib/setoresApi"
import { funcionariosApi } from "../../lib/funcionariosApi"
import {
  FIELD_LABEL,
  FIELD_WRAP,
  FIELD_INPUT,
  PLACEHOLDER_TEXT,
  STATUS_BADGE,
  STATUS_BADGE_SUCCESS,
  STATUS_BADGE_WARNING,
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

function SetorEditModal({ setor, onClose, onSuccess }) {
  const [nome, setNome] = useState("")
  const [ativo, setAtivo] = useState(true)
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    if (setor) {
      setNome(setor.nome)
      setAtivo(setor.ativo)
    }
  }, [setor])

  async function handleSubmit(event) {
    event.preventDefault()
    if (!nome.trim()) {
      toast.error("Informe o nome do setor.")
      return
    }
    setLoading(true)
    try {
      await setoresApi.update(setor.id, { nome: nome.trim(), ativo })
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
  const [loadingFuncionarios, setLoadingFuncionarios] = useState(true)

  const [newSector, setNewSector] = useState("")
  const [creating, setCreating] = useState(false)
  const [activeSetorId, setActiveSetorId] = useState(null)
  const [editingSetor, setEditingSetor] = useState(null)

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
    funcionariosApi
      .list({ status: "ativo", limit: 500 })
      .then((data) => setFuncionarios(data?.items ?? []))
      .catch((error) => toast.error(error.message || "Não foi possível carregar os funcionários."))
      .finally(() => setLoadingFuncionarios(false))
  }, [])

  const countBySetor = useMemo(() => {
    const map = new Map()
    funcionarios.forEach((f) => {
      if (f.setor_id == null) return
      map.set(f.setor_id, (map.get(f.setor_id) ?? 0) + 1)
    })
    return map
  }, [funcionarios])

  const funcionariosNoSetorAtivo = useMemo(
    () => funcionarios.filter((f) => f.setor_id === activeSetorId),
    [funcionarios, activeSetorId],
  )

  const activeSetor = setores.find((s) => s.id === activeSetorId)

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

  const tabs = setores.map((setor) => ({
    value: setor.id,
    label: setor.ativo ? setor.nome : `${setor.nome} (inativo)`,
    count: countBySetor.get(setor.id) ?? 0,
  }))

  const loading = loadingSetores || loadingFuncionarios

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
        <>
          <Tabs tabs={tabs} active={activeSetorId} onChange={setActiveSetorId} />

          <div className="mt-4">
            <div className="mb-3 flex items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <h3 className="font-heading text-sm font-bold text-[var(--color-text-h)]">{activeSetor?.nome}</h3>
                <span className={`${STATUS_BADGE} ${activeSetor?.ativo ? STATUS_BADGE_SUCCESS : STATUS_BADGE_WARNING}`}>
                  {activeSetor?.ativo ? "Ativo" : "Inativo"}
                </span>
              </div>
              <div className="flex items-center gap-3">
                <span className="text-xs font-semibold text-[var(--color-text-muted)]">
                  {funcionariosNoSetorAtivo.length} funcionário{funcionariosNoSetorAtivo.length === 1 ? "" : "s"} ativo
                  {funcionariosNoSetorAtivo.length === 1 ? "" : "s"}
                </span>
                {canWrite && activeSetor && (
                  <Button variant="ghost" icon={Pencil} onClick={() => setEditingSetor(activeSetor)}>
                    Editar
                  </Button>
                )}
              </div>
            </div>

            {funcionariosNoSetorAtivo.length === 0 ? (
              <p className={PLACEHOLDER_TEXT}>Nenhum funcionário ativo neste setor ainda.</p>
            ) : (
              <div className="flex flex-col gap-1">
                {funcionariosNoSetorAtivo.map((funcionario) => (
                  <div
                    key={funcionario.id}
                    className="flex items-center gap-3 rounded-xl px-2 py-2.5 transition-colors hover:bg-[var(--color-surface-alt)]"
                  >
                    <span className={`h-9 w-9 text-[13px] ${AVATAR_CHIP}`}>{initials(funcionario.nome)}</span>
                    <div className="flex min-w-0 flex-1 flex-col leading-tight">
                      <span className="text-sm font-semibold text-[var(--color-text-h)]">{funcionario.nome}</span>
                      <span className="truncate text-xs text-[var(--color-text-muted)]">{funcionario.cargo || "Sem cargo"}</span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </>
      )}

      <SetorEditModal setor={editingSetor} onClose={() => setEditingSetor(null)} onSuccess={fetchSetores} />
    </Card>
  )
}
