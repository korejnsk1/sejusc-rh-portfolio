package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/doctemplate"
	"sejuscrh-v4/backend/internal/frequencia"
	appmiddleware "sejuscrh-v4/backend/internal/middleware"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/internal/validate"
	"sejuscrh-v4/backend/pkg/response"
)

// DocumentTemplateHandler cuida do CRUD de templates (.docx com
// placeholders {{campo}}) e da geração de um documento preenchido a
// partir de um funcionário/estagiário — ver internal/doctemplate pro
// motor de substituição em si. Upload/exclusão de template são só
// admin/rh (mesmo padrão de escrita do resto da API); listar templates e
// GERAR um documento são leitura livre — gerar não persiste nada
// (nenhuma linha nova, nenhum arquivo em disco), só lê dados que um
// usuário autenticado qualquer já pode ler via GET /funcionarios/{id} ou
// GET /estagiarios/{id} (CPF incluso, mesmo nível de exposição).
type DocumentTemplateHandler struct {
	templates     *repository.DocumentTemplateRepository
	funcionarios  *repository.FuncionarioRepository
	estagiarios   *repository.EstagiarioRepository
	beneficiarios *repository.BeneficiarioRepository
	setores       *repository.SetorRepository
	audit         *audit.Logger
}

func NewDocumentTemplateHandler(
	templates *repository.DocumentTemplateRepository,
	funcionarios *repository.FuncionarioRepository,
	estagiarios *repository.EstagiarioRepository,
	beneficiarios *repository.BeneficiarioRepository,
	setores *repository.SetorRepository,
	auditLogger *audit.Logger,
) *DocumentTemplateHandler {
	return &DocumentTemplateHandler{
		templates: templates, funcionarios: funcionarios, estagiarios: estagiarios,
		beneficiarios: beneficiarios, setores: setores, audit: auditLogger,
	}
}

// Upload recebe um multipart/form-data com o campo "arquivo" (.docx) e,
// opcionalmente, "nome" (padrão: nome original do arquivo sem extensão)
// e "tipo" (rótulo livre — "declaracao"/"atestado"/"oficio" no frontend,
// mas o backend não valida um conjunto fechado).
func (h *DocumentTemplateHandler) Upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, validate.MaxDocumentTemplateSizeBytes+1<<20)
	if err := r.ParseMultipartForm(validate.MaxDocumentTemplateSizeBytes); err != nil {
		response.Error(w, http.StatusBadRequest, "arquivo excede o tamanho máximo permitido ou o formulário é inválido")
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
	if erroValidacao := validate.DocumentTemplate(header.Filename, int64(len(data))); erroValidacao != "" {
		response.Error(w, http.StatusBadRequest, erroValidacao)
		return
	}
	// Confirma que o .docx é processável (zip válido, com
	// word/document.xml) ANTES de gravar no banco — sem isso, um upload
	// de arquivo corrompido/renomeado só quebraria na hora de gerar um
	// documento, bem mais tarde e sem contexto de qual foi o problema.
	if _, err := doctemplate.Gerar(data, map[string]string{}); err != nil {
		response.Error(w, http.StatusBadRequest, "arquivo não é um .docx válido (não abre como Word)")
		return
	}

	nome := strings.TrimSpace(r.FormValue("nome"))
	if nome == "" {
		nome = strings.TrimSuffix(header.Filename, validate.ExtensaoDocumento(header.Filename))
	}
	var tipo *string
	if t := strings.TrimSpace(r.FormValue("tipo")); t != "" {
		tipo = &t
	}
	var criadoPor *int64
	if claims, ok := appmiddleware.FromContext(r.Context()); ok {
		criadoPor = &claims.UserID
	}

	tpl := &models.DocumentTemplate{Nome: nome, Tipo: tipo, Conteudo: data, CriadoPor: criadoPor}
	id, err := h.templates.Create(r.Context(), tpl)
	if err != nil {
		response.ServerError(w, r, err, "erro ao salvar template")
		return
	}

	salvo, err := h.templates.FindByID(r.Context(), id)
	if err != nil {
		response.ServerError(w, r, err, "template salvo, mas erro ao confirmar o registro")
		return
	}
	salvo.Conteudo = nil // resposta do upload não precisa devolver o binário de volta

	h.audit.Log(r, "criar", "document_template", &id, fmt.Sprintf("template %q cadastrado", nome), nil)
	response.JSON(w, http.StatusCreated, salvo)
}

// List devolve todos os templates (sem o conteúdo binário — ver
// DocumentTemplateRepository.List).
func (h *DocumentTemplateHandler) List(w http.ResponseWriter, r *http.Request) {
	out, err := h.templates.List(r.Context())
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar templates")
		return
	}
	response.JSON(w, http.StatusOK, out)
}

// Delete remove um template — sem soft-delete (ver
// DocumentTemplateRepository.Delete).
func (h *DocumentTemplateHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	if err := h.templates.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "template não encontrado")
			return
		}
		response.ServerError(w, r, err, "erro ao excluir template")
		return
	}
	h.audit.Log(r, "excluir", "document_template", &id, "template excluído", nil)
	response.JSON(w, http.StatusOK, map[string]string{"status": "excluido"})
}

type gerarDocumentoRequest struct {
	TipoPessoa string // "funcionario" | "estagiario"
	PessoaID   int64
}

// Gerar substitui os placeholders do template pelos dados do
// funcionário/estagiário informado e devolve o .docx resultante como
// download — GET com query params (?tipo_pessoa=&pessoa_id=), não POST:
// não persiste nada (o mesmo par template+pessoa pode ser gerado quantas
// vezes quiser, sempre com os dados mais atuais), então não é uma
// escrita de verdade. Mesmo padrão de GET /funcionarios/{id}/frequencia
// (download, também sem side-effect) — e deixa o frontend reaproveitar
// downloadFile() de lib/api.js sem precisar de um helper novo só pra
// isto.
func (h *DocumentTemplateHandler) Gerar(w http.ResponseWriter, r *http.Request) {
	templateID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}

	req := gerarDocumentoRequest{TipoPessoa: r.URL.Query().Get("tipo_pessoa")}
	req.PessoaID, err = strconv.ParseInt(r.URL.Query().Get("pessoa_id"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "pessoa_id inválido")
		return
	}
	if req.TipoPessoa != "funcionario" && req.TipoPessoa != "estagiario" {
		response.Error(w, http.StatusBadRequest, "tipo_pessoa precisa ser \"funcionario\" ou \"estagiario\"")
		return
	}
	if req.PessoaID <= 0 {
		response.Error(w, http.StatusBadRequest, "pessoa_id é obrigatório")
		return
	}

	tpl, err := h.templates.FindByID(r.Context(), templateID)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "template não encontrado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar template")
		return
	}

	valores, nomePessoa, ok := h.valoresParaGeracao(w, r, req)
	if !ok {
		return // resposta de erro (404/500) já escrita por valoresParaGeracao
	}

	resultado, err := doctemplate.Gerar(tpl.Conteudo, valores)
	if err != nil {
		response.ServerError(w, r, err, "erro ao gerar documento")
		return
	}

	nomeArquivo := nomeArquivoGerado(tpl.Nome, nomePessoa)
	h.audit.Log(r, "gerar", "document_template", &templateID,
		fmt.Sprintf("documento %q gerado a partir do template %q para %s", nomeArquivo, tpl.Nome, nomePessoa), nil)

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nomeArquivo))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(resultado.Documento)
}

// valoresParaGeracao busca o funcionário/estagiário e monta o map de
// placeholders disponíveis. `ok=false` significa que a resposta de erro
// (404/500) já foi escrita — mesmo padrão de
// DocumentoHandler.funcionarioExists/estagiarioExists — o chamador só
// precisa retornar nesse caso, sem escrever nada mais.
func (h *DocumentTemplateHandler) valoresParaGeracao(
	w http.ResponseWriter, r *http.Request, req gerarDocumentoRequest,
) (valores map[string]string, nomePessoa string, ok bool) {
	hoje := time.Now().Format("02/01/2006")

	if req.TipoPessoa == "funcionario" {
		f, err := h.funcionarios.FindByID(r.Context(), req.PessoaID)
		if errors.Is(err, repository.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "funcionário não encontrado")
			return nil, "", false
		}
		if err != nil {
			response.ServerError(w, r, err, "erro ao buscar funcionário")
			return nil, "", false
		}

		var executivaPasta string
		if f.SetorID != nil {
			executivaPasta, err = h.setores.ResolverExecutivaPasta(r.Context(), *f.SetorID)
			if err != nil {
				response.ServerError(w, r, err, "erro ao resolver executiva/pasta do funcionário")
				return nil, "", false
			}
		}

		beneficiarios, err := h.beneficiarios.ListByFuncionario(r.Context(), f.ID)
		if err != nil {
			response.ServerError(w, r, err, "erro ao buscar beneficiários do funcionário")
			return nil, "", false
		}

		valores := map[string]string{
			"nome":       f.Nome,
			"cpf":        formatarCPF(f.CPF),
			"data_atual": hoje,
			"cargo":      ptrOuVazio(f.Cargo),
			"funcao":     ptrOuVazio(f.Funcao),
			"matricula":  ptrOuVazio(f.Matricula),
			"vinculo":    labelVinculo(f.Vinculo),
			"setor":      ptrOuVazio(f.SecretariaLotacao),

			// Campos da Ficha Funcional (migrations/000007_ficha_funcional
			// + models.Funcionario) — ver API.md pra tabela completa.
			"endereco":              f.Endereco,
			"telefone":              f.Telefone,
			"rg":                    f.RG,
			"orgao_emissor":         f.OrgaoEmissor,
			"pis":                   f.PIS,
			"titulo_eleitor":        f.TituloEleitor,
			"zona_secao":            f.ZonaSecao,
			"contato_emergencia":    f.ContatoEmergencia,
			"nome_pai":              f.NomePai,
			"nome_mae":              f.NomeMae,
			"carteira_profissional": f.CarteiraProfissional,
			"naturalidade":          ptrOuVazio(f.Naturalidade),
			"nacionalidade":         ptrOuVazio(f.Nacionalidade),
			"raca":                  ptrOuVazio(f.Raca),
			"tipo_sanguineo":        ptrOuVazio(f.TipoSanguineo),
			"servico_militar":       ptrOuVazio(f.ServicoMilitar),
			"sexo":                  labelSexo(f.Sexo),
			"estado_civil":          ptrOuVazio(f.EstadoCivil),
			"pcd":                   labelSimNao(f.PCD),
			"pcd_tipo":              ptrOuVazio(f.PCDTipo),
			"grau_instrucao":        labelGrauInstrucao(f.GrauInstrucao),
			"carga_horaria":         ptrOuVazio(f.CargaHoraria),
			"horario_entrada":       ptrOuVazio(f.HorarioEntrada),
			"horario_saida":         ptrOuVazio(f.HorarioSaida),
			"descanso_semanal":      ptrOuVazio(f.DescansoSemanal),
			"doe_nomeacao":          ptrOuVazio(f.DOENomeacao),
			"doe_desligamento":      ptrOuVazio(f.DOEDesligamento),
			"executiva_pasta":       executivaPasta,

			"data_nascimento":   formatarData(f.DataNascimento),
			"data_admissao":     formatarData(f.DataAdmissao),
			"data_nomeacao":     formatarData(f.DataNomeacao),
			"data_posse":        formatarData(f.DataPosse),
			"data_publicacao":   formatarData(f.DataPublicacao),
			"inicio_atividades": formatarData(f.InicioAtividades), // "DATA DE EXERCÍCIO" na Ficha Funcional
			"data_desligamento": formatarData(f.DataDesligamento),
		}
		// Sempre popula as 5 linhas (mesmo sem beneficiário nessa posição)
		// — diferente de um placeholder "esquecido" no template, uma linha
		// vazia da tabela é o comportamento CORRETO aqui, não um aviso de
		// campo não resolvido (ver doctemplate.Gerar: placeholder sem
		// valor no map fica intacto no documento, "{{beneficiario3_nome}}"
		// literal — o que queremos é uma célula em branco).
		for i := 0; i < 5; i++ {
			n := i + 1
			var nome, parentesco, nascimento string
			if i < len(beneficiarios) {
				b := beneficiarios[i]
				nome, parentesco, nascimento = b.Nome, ptrOuVazio(b.Parentesco), formatarData(b.DataNascimento)
			}
			valores[fmt.Sprintf("beneficiario%d_nome", n)] = nome
			valores[fmt.Sprintf("beneficiario%d_parentesco", n)] = parentesco
			valores[fmt.Sprintf("beneficiario%d_nascimento", n)] = nascimento
		}
		return valores, f.Nome, true
	}

	e, err := h.estagiarios.FindByID(r.Context(), req.PessoaID)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "estagiário não encontrado")
		return nil, "", false
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar estagiário")
		return nil, "", false
	}
	return map[string]string{
		"nome":       e.Nome,
		"cpf":        formatarCPF(e.CPF),
		"data_atual": hoje,
		"cargo":      ptrOuVazio(e.Cargo),
		"matricula":  e.RA,
		"curso":      ptrOuVazio(e.Curso),
		"setor":      ptrOuVazio(e.SecretariaLotacao),
	}, e.Nome, true
}

func ptrOuVazio(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

var somenteDigitos = regexp.MustCompile(`\D`)

// formatarCPF recebe um CPF só de dígitos (ou já formatado — normaliza
// primeiro) e devolve no formato 000.000.000-00. CPF fora do padrão (ex.:
// campo vazio, dado legado incompleto) devolve como veio, sem tentar
// forçar uma máscara que não faz sentido.
func formatarCPF(cpf string) string {
	digitos := somenteDigitos.ReplaceAllString(cpf, "")
	if len(digitos) != 11 {
		return cpf
	}
	return fmt.Sprintf("%s.%s.%s-%s", digitos[0:3], digitos[3:6], digitos[6:9], digitos[9:11])
}

// formatarData devolve uma *models.Date no formato dd/mm/aaaa — nil ou
// data zerada (Date{}) vira string vazia, nunca "0001-01-01" (mesmo
// cuidado que MarshalJSON de models.Date já toma, ver date.go).
func formatarData(d *models.Date) string {
	if d == nil || d.IsZero() {
		return ""
	}
	return d.Format("02/01/2006")
}

func labelSimNao(v bool) string {
	if v {
		return "Sim"
	}
	return "Não"
}

// labelVinculo traduz o ENUM `vinculo` (efetivo/comissionado) pro rótulo
// que a Ficha Funcional usa no campo "REGIME JURÍDICO" (ex.: "EM
// COMISSÃO" no modelo real). Valor desconhecido/nil devolve como veio —
// nunca esconde um dado que o formulário permitiu gravar.
func labelVinculo(v *string) string {
	if v == nil {
		return ""
	}
	switch *v {
	case "efetivo":
		return "Efetivo"
	case "comissionado":
		return "Em Comissão"
	default:
		return *v
	}
}

func labelSexo(v *string) string {
	if v == nil {
		return ""
	}
	switch strings.ToUpper(*v) {
	case "M", "MASCULINO":
		return "Masculino"
	case "F", "FEMININO":
		return "Feminino"
	default:
		return *v
	}
}

var labelGrauInstrucaoPorValor = map[string]string{
	"fundamental_incompleto": "Fundamental Incompleto",
	"fundamental_completo":   "Fundamental Completo",
	"medio_incompleto":       "Médio Incompleto",
	"medio_completo":         "Médio Completo",
	"superior_incompleto":    "Superior Incompleto",
	"superior_completo":      "Superior Completo",
	"pos_graduacao":          "Pós-graduação",
	"mestrado":               "Mestrado",
	"doutorado":              "Doutorado",
}

// labelGrauInstrucao traduz o ENUM `grau_instrucao`
// (migrations/000007_ficha_funcional) pro rótulo em português usado na
// Ficha Funcional.
func labelGrauInstrucao(v *string) string {
	if v == nil {
		return ""
	}
	if label, ok := labelGrauInstrucaoPorValor[*v]; ok {
		return label
	}
	return *v
}

var caracterNaoPermitidoEmArquivo = regexp.MustCompile(`[^A-Za-z0-9_]`)

// nomeArquivoGerado monta um nome de arquivo previsível e sem acento —
// mesma função (frequencia.RemoverAcentos) e mesmo motivo já usados em
// internal/handlers/frequencia_handler.go: "João da Conceição" virando
// "Joo_da_Conceio.docx" (letras acentuadas descartadas em vez de
// substituídas) é confuso pra qualquer funcionário com nome acentuado, a
// norma e não a exceção em nomes brasileiros.
func nomeArquivoGerado(nomeTemplate, nomePessoa string) string {
	limpo := func(s string) string {
		s = strings.ReplaceAll(strings.TrimSpace(frequencia.RemoverAcentos(s)), " ", "_")
		return caracterNaoPermitidoEmArquivo.ReplaceAllString(s, "")
	}
	return fmt.Sprintf("%s_%s.docx", limpo(nomeTemplate), limpo(nomePessoa))
}
