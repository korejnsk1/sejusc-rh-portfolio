import { api, apiUpload, downloadFile, saveBlob, toQuery } from "./api"

// Documentos anexados a funcionário OU estagiário (nunca os dois — ver
// CHECK chk_documentos_dono no schema). Download é leitura livre; upload/
// arquivar/reativar/excluir só admin/rh (ver router.go).
export const documentosApi = {
  listPorFuncionario: (funcionarioId, incluirArquivados) =>
    api.get(`/funcionarios/${funcionarioId}/documentos${toQuery({ incluir_arquivados: incluirArquivados || undefined })}`),
  listPorEstagiario: (estagiarioId, incluirArquivados) =>
    api.get(`/estagiarios/${estagiarioId}/documentos${toQuery({ incluir_arquivados: incluirArquivados || undefined })}`),

  upload: ({ file, tipoDocumento, funcionarioId, estagiarioId }) => {
    const formData = new FormData()
    formData.append("arquivo", file)
    if (tipoDocumento) formData.append("tipo_documento", tipoDocumento)
    if (funcionarioId != null) formData.append("funcionario_id", String(funcionarioId))
    if (estagiarioId != null) formData.append("estagiario_id", String(estagiarioId))
    return apiUpload("/documentos", formData)
  },

  async download(id, filename) {
    const { blob, filename: serverFilename } = await downloadFile(`/documentos/${id}`)
    saveBlob(blob, filename || serverFilename)
  },

  // Mesma rota de download, mas devolve o blob em vez de disparar o
  // "salvar como" do navegador — usado pra pré-visualização inline
  // (imagem/PDF), onde o conteúdo é exibido na tela, não baixado.
  fetchBlob(id) {
    return downloadFile(`/documentos/${id}`)
  },

  arquivar: (id) => api.put(`/documentos/${id}/arquivar`),
  reativar: (id) => api.put(`/documentos/${id}/reativar`),
  remove: (id) => api.delete(`/documentos/${id}`),
}
