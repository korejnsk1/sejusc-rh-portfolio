package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/documentos"
	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/internal/validate"
	"sejuscrh-v4/backend/pkg/response"
)

// DocumentoHandler cuida de upload/download/listagem/arquivamento de
// anexos de funcionários e estagiários. Usa FuncionarioRepository/
// EstagiarioRepository só pra confirmar que o dono existe antes de
// aceitar um upload (mesmo motivo de FuncionarioSubrecursosHandler: sem
// isso, um id inexistente estouraria como erro de FK constraint em vez de
// um 404 claro).
type DocumentoHandler struct {
	documentos   *repository.DocumentoRepository
	funcionarios *repository.FuncionarioRepository
	estagiarios  *repository.EstagiarioRepository
	storage      *documentos.Storage
	audit        *audit.Logger
}

func NewDocumentoHandler(
	documentosRepo *repository.DocumentoRepository,
	funcionarios *repository.FuncionarioRepository,
	estagiarios *repository.EstagiarioRepository,
	storage *documentos.Storage,
	auditLogger *audit.Logger,
) *DocumentoHandler {
	return &DocumentoHandler{
		documentos: documentosRepo, funcionarios: funcionarios, estagiarios: estagiarios,
		storage: storage, audit: auditLogger,
	}
}

// Upload recebe um multipart/form-data com o campo de arquivo "arquivo" e,
// obrigatoriamente, exatamente um de "funcionario_id"/"estagiario_id"
// (campos de formulário, não da URL — mesmo documento poderia em teoria
// ser reaproveitado, mas o schema atual força 1:1 com o dono, ver CHECK
// chk_documentos_dono). "tipo_documento" é opcional (ex.: "RG", "CPF",
// "Diploma", texto livre).
func (h *DocumentoHandler) Upload(w http.ResponseWriter, r *http.Request) {
	// Body inteiro (arquivo + demais campos do form) não pode passar do
	// limite — sem isso, um upload gigante seria lido inteiro pra memória
	// antes de qualquer validação rejeitar.
	r.Body = http.MaxBytesReader(w, r.Body, validate.MaxDocumentoSizeBytes+1<<20)
	if err := r.ParseMultipartForm(validate.MaxDocumentoSizeBytes); err != nil {
		response.Error(w, http.StatusBadRequest, "arquivo excede o tamanho máximo permitido ou o formulário é inválido")
		return
	}

	funcionarioID, estagiarioID, msg := parseDonoDocumento(r)
	if msg != "" {
		response.Error(w, http.StatusBadRequest, msg)
		return
	}
	if funcionarioID != nil && !h.funcionarioExists(w, r, *funcionarioID) {
		return
	}
	if estagiarioID != nil && !h.estagiarioExists(w, r, *estagiarioID) {
		return
	}

	file, header, err := r.FormFile("arquivo")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "campo 'arquivo' é obrigatório")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		response.ServerError(w, r, err, "erro ao ler arquivo enviado")
		return
	}
	if erroValidacao := validate.Documento(header.Filename, int64(len(data))); erroValidacao != "" {
		response.Error(w, http.StatusBadRequest, erroValidacao)
		return
	}

	nomeArmazenado, err := documentos.NomeArmazenado(header.Filename)
	if err != nil {
		response.ServerError(w, r, err, "erro ao preparar armazenamento do arquivo")
		return
	}
	relPath, err := h.storage.Save(nomeArmazenado, data)
	if err != nil {
		response.ServerError(w, r, err, "erro ao gravar arquivo")
		return
	}

	soma := sha256.Sum256(data)
	checksum := hex.EncodeToString(soma[:])
	tamanho := int64(len(data))

	var tipoDocumento *string
	if tipo := r.FormValue("tipo_documento"); tipo != "" {
		tipoDocumento = &tipo
	}
	var enviadoPor *int64
	if claims, ok := appmiddleware.FromContext(r.Context()); ok {
		enviadoPor = &claims.UserID
	}

	doc := &models.Documento{
		NomeOriginal:   header.Filename,
		NomeArmazenado: nomeArmazenado,
		CaminhoArquivo: relPath,
		ChecksumSHA256: &checksum,
		TamanhoBytes:   &tamanho,
		TipoDocumento:  tipoDocumento,
		FuncionarioID:  funcionarioID,
		EstagiarioID:   estagiarioID,
		Status:         models.StatusDocumentoAtivo,
		EnviadoPor:     enviadoPor,
	}
	id, err := h.documentos.Create(r.Context(), doc)
	if err != nil {
		// O arquivo já foi gravado em disco antes do INSERT — se o
		// registro não pôde ser criado, o arquivo órfão não serve de
		// nada; melhor esforço pra não vazar espaço em disco.
		_ = h.storage.Delete(relPath)
		response.ServerError(w, r, err, "erro ao registrar documento")
		return
	}
	// Rebusca em vez de só setar doc.ID = id: created_at é preenchido pelo
	// MySQL (DEFAULT CURRENT_TIMESTAMP), não pelo Go — devolver `doc` como
	// estava antes do INSERT mostraria "0001-01-01" no lugar da data real.
	salvo, err := h.documentos.FindByID(r.Context(), id)
	if err != nil {
		response.ServerError(w, r, err, "documento salvo, mas erro ao confirmar o registro")
		return
	}

	dono := donoDescricao(funcionarioID, estagiarioID)
	h.audit.Log(r, "criar", "documento", &id, fmt.Sprintf("documento %q anexado a %s", header.Filename, dono), salvo)
	response.JSON(w, http.StatusCreated, salvo)
}

// Download serve o conteúdo de um documento — qualquer papel autenticado
// (leitura). Recusa baixar um documento removido (mas permite arquivado —
// arquivar não é a mesma coisa que excluir). Recalcula o checksum do que
// está em disco e recusa servir se não bater com o gravado no upload —
// sinal de corrupção/adulteração do arquivo em disco.
func (h *DocumentoHandler) Download(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	doc, err := h.documentos.FindByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "documento não encontrado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar documento")
		return
	}
	if doc.Status == models.StatusDocumentoRemovido {
		response.Error(w, http.StatusNotFound, "documento não encontrado")
		return
	}

	data, err := h.storage.Read(doc.CaminhoArquivo)
	if err != nil {
		response.ServerError(w, r, err, "erro ao ler arquivo")
		return
	}
	if doc.ChecksumSHA256 != nil {
		soma := sha256.Sum256(data)
		if hex.EncodeToString(soma[:]) != *doc.ChecksumSHA256 {
			response.ServerError(w, r, fmt.Errorf("checksum não confere para documento #%d", id), "arquivo armazenado está corrompido")
			return
		}
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, doc.NomeOriginal))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// ListPorFuncionario/ListPorEstagiario ficam penduradas nas rotas
// aninhadas /funcionarios/{id}/documentos e /estagiarios/{id}/documentos
// (mesmo padrão de FuncionarioSubrecursosHandler).
func (h *DocumentoHandler) ListPorFuncionario(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	incluirTodos := r.URL.Query().Get("incluir_arquivados") == "true"
	out, err := h.documentos.ListByFuncionario(r.Context(), funcionarioID, incluirTodos)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar documentos")
		return
	}
	response.JSON(w, http.StatusOK, out)
}

func (h *DocumentoHandler) ListPorEstagiario(w http.ResponseWriter, r *http.Request) {
	estagiarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	incluirTodos := r.URL.Query().Get("incluir_arquivados") == "true"
	out, err := h.documentos.ListByEstagiario(r.Context(), estagiarioID, incluirTodos)
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar documentos")
		return
	}
	response.JSON(w, http.StatusOK, out)
}

func (h *DocumentoHandler) Arquivar(w http.ResponseWriter, r *http.Request) {
	h.mudarStatus(w, r, models.StatusDocumentoArquivado, "arquivar", "documento arquivado")
}

func (h *DocumentoHandler) Reativar(w http.ResponseWriter, r *http.Request) {
	h.mudarStatus(w, r, models.StatusDocumentoAtivo, "reativar", "documento reativado")
}

// Delete é uma exclusão lógica (status=removido) — o arquivo em disco não
// é apagado, só deixa de aparecer nas listagens/downloads (ver
// models.Documento e internal/documentos.Storage.Delete, que existe mas
// não é chamado aqui de propósito).
func (h *DocumentoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	h.mudarStatus(w, r, models.StatusDocumentoRemovido, "excluir", "documento removido")
}

func (h *DocumentoHandler) mudarStatus(w http.ResponseWriter, r *http.Request, novoStatus, acao, mensagem string) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.documentos.UpdateStatus(r.Context(), id, novoStatus); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "documento não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao atualizar documento")
		return
	}
	h.audit.Log(r, acao, "documento", &id, mensagem, nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": novoStatus})
}

func (h *DocumentoHandler) funcionarioExists(w http.ResponseWriter, r *http.Request, id int64) bool {
	if _, err := h.funcionarios.FindByID(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "funcionário não encontrado")
			return false
		}
		response.ServerError(w, r, err, "erro ao verificar funcionário")
		return false
	}
	return true
}

func (h *DocumentoHandler) estagiarioExists(w http.ResponseWriter, r *http.Request, id int64) bool {
	if _, err := h.estagiarios.FindByID(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "estagiário não encontrado")
			return false
		}
		response.ServerError(w, r, err, "erro ao verificar estagiário")
		return false
	}
	return true
}

// parseDonoDocumento lê funcionario_id/estagiario_id do formulário e
// garante que exatamente um dos dois foi informado — espelha o CHECK
// chk_documentos_dono do schema, mas com uma mensagem de erro utilizável
// em vez de estourar como erro de constraint (500).
func parseDonoDocumento(r *http.Request) (funcionarioID, estagiarioID *int64, erro string) {
	fRaw := r.FormValue("funcionario_id")
	eRaw := r.FormValue("estagiario_id")
	if (fRaw == "") == (eRaw == "") {
		return nil, nil, "informe exatamente um de funcionario_id ou estagiario_id"
	}
	if fRaw != "" {
		id, err := strconv.ParseInt(fRaw, 10, 64)
		if err != nil {
			return nil, nil, "funcionario_id inválido"
		}
		return &id, nil, ""
	}
	id, err := strconv.ParseInt(eRaw, 10, 64)
	if err != nil {
		return nil, nil, "estagiario_id inválido"
	}
	return nil, &id, ""
}

func donoDescricao(funcionarioID, estagiarioID *int64) string {
	if funcionarioID != nil {
		return fmt.Sprintf("funcionário #%d", *funcionarioID)
	}
	return fmt.Sprintf("estagiário #%d", *estagiarioID)
}
