import { api, apiUpload, downloadFile, saveBlob } from "./api"

// Templates de documento (.docx com placeholders {{campo}} — ver
// internal/doctemplate no backend). Listar e gerar são leitura livre
// (gerar não persiste nada, só lê dado que qualquer papel autenticado já
// pode ler via GET /funcionarios|estagiarios/{id}); upload/exclusão só
// admin/rh (ver router.go).
export const documentTemplatesApi = {
  list: () => api.get("/document-templates"),

  upload: ({ file, nome, tipo }) => {
    const formData = new FormData()
    formData.append("arquivo", file)
    if (nome) formData.append("nome", nome)
    if (tipo) formData.append("tipo", tipo)
    return apiUpload("/document-templates", formData)
  },

  remove: (id) => api.delete(`/document-templates/${id}`),

  // Gera o documento (funcionário ou estagiário) e já dispara o
  // download no navegador — mesmo padrão de frequenciaApi.baixarPDF.
  async gerar(templateId, { tipoPessoa, pessoaId }) {
    const { blob, filename } = await downloadFile(
      `/document-templates/${templateId}/gerar?tipo_pessoa=${tipoPessoa}&pessoa_id=${pessoaId}`,
    )
    saveBlob(blob, filename)
  },
}
