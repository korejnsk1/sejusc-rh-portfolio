package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/frequencia"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

// FrequenciaHandler gera e serve as folhas de frequência (PDF individual)
// e os lotes por setor (ZIP) — ver internal/frequencia pra geração em si.
type FrequenciaHandler struct {
	funcionarios *repository.FuncionarioRepository
	feriados     *repository.FeriadoRepository
	arquivosPDF  *repository.ArquivoPDFRepository
	arquivosZip  *repository.ArquivoZipRepository
	setores      *repository.SetorRepository
	storage      *frequencia.Storage
	audit        *audit.Logger
}

func NewFrequenciaHandler(
	funcionarios *repository.FuncionarioRepository,
	feriados *repository.FeriadoRepository,
	arquivosPDF *repository.ArquivoPDFRepository,
	arquivosZip *repository.ArquivoZipRepository,
	setores *repository.SetorRepository,
	storage *frequencia.Storage,
	auditLogger *audit.Logger,
) *FrequenciaHandler {
	return &FrequenciaHandler{
		funcionarios: funcionarios, feriados: feriados,
		arquivosPDF: arquivosPDF, arquivosZip: arquivosZip,
		setores: setores,
		storage: storage, audit: auditLogger,
	}
}

// anoMesFromQuery lê ?ano= e ?mes= (padrão: mês/ano atuais) e valida.
func anoMesFromQuery(r *http.Request) (ano, mes int, err error) {
	now := time.Now()
	ano = parseIntDefault(r.URL.Query().Get("ano"), now.Year())
	mes = parseIntDefault(r.URL.Query().Get("mes"), int(now.Month()))
	if mes < 1 || mes > 12 {
		return 0, 0, fmt.Errorf("mês inválido: use 1-12")
	}
	if ano < 2000 || ano > 2100 {
		return 0, 0, fmt.Errorf("ano inválido")
	}
	return ano, mes, nil
}

// feriadosDoAno retorna (feriados, pontosFacultativos) separadamente — o
// documento oficial trata os dois de forma diferente (rótulo diferente na
// folha), replicando o comportamento do sistema anterior. `feriados` já
// inclui os nacionais/estaduais calculados (ver
// frequencia.FeriadosNacionaisEEstaduais) mesclados com os municipais
// cadastrados em /api/feriados — só os municipais têm
// `ponto_facultativo` como opção; os nacionais/estaduais nunca são ponto
// facultativo aqui.
func (h *FrequenciaHandler) feriadosDoAno(r *http.Request, ano int) (feriados, pontosFacultativos []time.Time, err error) {
	lista, err := h.feriados.ListByAno(r.Context(), ano)
	if err != nil {
		return nil, nil, err
	}

	feriados = frequencia.FeriadosNacionaisEEstaduais(ano)
	for _, f := range lista {
		if f.Data == nil {
			continue
		}
		if f.PontoFacultativo {
			pontosFacultativos = append(pontosFacultativos, f.Data.Time)
		} else {
			feriados = append(feriados, f.Data.Time)
		}
	}
	return feriados, pontosFacultativos, nil
}

func funcionarioInfo(f *models.Funcionario) frequencia.FuncionarioInfo {
	info := frequencia.FuncionarioInfo{
		Nome:           f.Nome,
		HorarioEntrada: frequencia.FormatarHorario(f.HorarioEntrada),
		HorarioSaida:   frequencia.FormatarHorario(f.HorarioSaida),
	}
	if f.Matricula != nil {
		info.Matricula = *f.Matricula
	}
	if f.Cargo != nil {
		info.Cargo = *f.Cargo
	}
	if f.Funcao != nil {
		info.Funcao = *f.Funcao
	}
	if f.SecretariaLotacao != nil {
		info.SecretariaLotacao = *f.SecretariaLotacao
	}
	return info
}

// GerarPDF gera (ou regenera) a folha de frequência individual de um
// funcionário para um mês/ano e grava em disco — admin/rh. Regenerar
// sobrescreve a versão anterior no mesmo caminho (ver
// frequencia.PathPDF), então não acumula arquivo órfão por reemissão.
func (h *FrequenciaHandler) GerarPDF(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	ano, mes, err := anoMesFromQuery(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	funcionario, err := h.funcionarios.FindByID(r.Context(), funcionarioID)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "funcionário não encontrado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar funcionário")
		return
	}

	pdfBytes, err := h.gerarPDFBytes(r, funcionario, ano, mes)
	if err != nil {
		response.ServerError(w, r, err, "erro ao gerar folha de frequência")
		return
	}

	caminho := frequencia.PathPDF(funcionarioID, ano, mes)
	if err := h.storage.Save(caminho, pdfBytes); err != nil {
		response.ServerError(w, r, err, "erro ao salvar folha de frequência")
		return
	}
	id, err := h.arquivosPDF.Create(r.Context(), &models.ArquivoPDF{FuncionarioID: funcionarioID, CaminhoPDF: caminho})
	if err != nil {
		response.ServerError(w, r, err, "erro ao registrar folha de frequência")
		return
	}

	h.audit.Log(r, "criar", "frequencia_pdf", &id,
		fmt.Sprintf("folha de %02d/%d gerada para %s", mes, ano, funcionario.Nome), nil)
	response.JSON(w, http.StatusCreated, map[string]any{"id": id, "caminho": caminho})
}

func (h *FrequenciaHandler) gerarPDFBytes(r *http.Request, funcionario *models.Funcionario, ano, mes int) ([]byte, error) {
	feriados, pontosFacultativos, err := h.feriadosDoAno(r, ano)
	if err != nil {
		return nil, fmt.Errorf("buscar feriados: %w", err)
	}
	dias := frequencia.MontarDiasDoMes(ano, mes, feriados, pontosFacultativos)
	return frequencia.GerarFolhaFrequencia(funcionarioInfo(funcionario), ano, mes, dias)
}

// DownloadPDF serve a folha já gerada — qualquer papel autenticado (é
// leitura). 404 se ainda não foi gerada pra esse mês (ver GerarPDF).
func (h *FrequenciaHandler) DownloadPDF(w http.ResponseWriter, r *http.Request) {
	funcionarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	ano, mes, err := anoMesFromQuery(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	caminho := frequencia.PathPDF(funcionarioID, ano, mes)
	if !h.storage.Exists(caminho) {
		response.Error(w, http.StatusNotFound, "folha ainda não gerada para esse mês — peça a um admin/rh pra gerar primeiro")
		return
	}
	data, err := h.storage.Read(caminho)
	if err != nil {
		response.ServerError(w, r, err, "erro ao ler folha de frequência")
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="frequencia_%d_%04d-%02d.pdf"`, funcionarioID, ano, mes))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// GerarZip empacota as folhas de frequência de todos os funcionários
// ativos de uma lotação num único ZIP — gera qualquer folha que ainda
// não exista antes de empacotar. admin/rh.
func (h *FrequenciaHandler) GerarZip(w http.ResponseWriter, r *http.Request) {
	ano, mes, err := anoMesFromQuery(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	setorID, err := parseSetorIDParam(r.URL.Query().Get("setor_id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "setor_id inválido")
		return
	}
	if setorID == nil {
		response.Error(w, http.StatusBadRequest, "setor_id é obrigatório")
		return
	}
	// Só existência importa aqui, não `ativo` — GerarZip é um relatório
	// de leitura (não atribui ninguém a um setor novo), então um setor
	// desativado que ainda tenha funcionários ativos apontando pra ele
	// (transição, setor em extinção etc.) continua podendo gerar a folha
	// dessas pessoas. Ver resolverSetorAtivo, que é pro caso oposto
	// (impedir NOVAS atribuições a um setor inativo).
	setorObj, err := h.setores.FindByID(r.Context(), *setorID)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "setor não encontrado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao verificar setor")
		return
	}
	setor := setorObj.Nome

	// Limit alto de propósito: aqui queremos TODOS os funcionários da
	// lotação num lote só, não uma página — o volume deste sistema
	// (milhares de registros no total, dezenas por setor) torna isso
	// seguro na prática. Ver FuncionarioFilter.
	funcionarios, _, err := h.funcionarios.List(r.Context(), repository.FuncionarioFilter{
		SetorID: setorID, Status: "ativo", Limit: 5000,
	})
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar funcionários da lotação")
		return
	}
	if len(funcionarios) == 0 {
		response.Error(w, http.StatusNotFound, "nenhum funcionário ativo encontrado nessa lotação")
		return
	}

	arquivos := make([]frequencia.ArquivoNoZip, 0, len(funcionarios))
	usados := map[string]int{}
	for _, f := range funcionarios {
		pdfBytes, err := h.gerarPDFBytes(r, f, ano, mes)
		if err != nil {
			response.ServerError(w, r, err, "erro ao gerar folha de "+f.Nome)
			return
		}
		caminho := frequencia.PathPDF(f.ID, ano, mes)
		if err := h.storage.Save(caminho, pdfBytes); err != nil {
			response.ServerError(w, r, err, "erro ao salvar folha de "+f.Nome)
			return
		}
		if _, err := h.arquivosPDF.Create(r.Context(), &models.ArquivoPDF{FuncionarioID: f.ID, CaminhoPDF: caminho}); err != nil {
			response.ServerError(w, r, err, "erro ao registrar folha de "+f.Nome)
			return
		}

		nome := nomeArquivoUnico(f.Nome, usados) + ".pdf"
		arquivos = append(arquivos, frequencia.ArquivoNoZip{NomeArquivo: nome, Conteudo: pdfBytes})
	}

	zipBytes, err := frequencia.MontarZip(arquivos)
	if err != nil {
		response.ServerError(w, r, err, "erro ao montar zip")
		return
	}

	caminhoZip := frequencia.PathZip(setor, ano, mes)
	if err := h.storage.Save(caminhoZip, zipBytes); err != nil {
		response.ServerError(w, r, err, "erro ao salvar zip")
		return
	}

	tipo := "frequencia"
	mesStr := fmt.Sprintf("%02d", mes)
	anoStr := fmt.Sprintf("%d", ano)
	nome := fmt.Sprintf("Frequência %s - %02d/%d", setor, mes, ano)
	id, err := h.arquivosZip.Create(r.Context(), &models.ArquivoZip{
		Mes: mesStr, Ano: &anoStr, Setor: &setor, Tipo: &tipo, Nome: &nome, CaminhoZip: caminhoZip,
	})
	if err != nil {
		response.ServerError(w, r, err, "erro ao registrar zip")
		return
	}

	h.audit.Log(r, "criar", "frequencia_zip", &id,
		fmt.Sprintf("lote de %02d/%d gerado para %s (%d funcionários)", mes, ano, setor, len(funcionarios)), nil)
	response.JSON(w, http.StatusCreated, map[string]any{"id": id, "caminho": caminhoZip, "total_funcionarios": len(funcionarios)})
}

// nomeArquivoUnico transforma um nome em um nome de arquivo seguro,
// desambiguando homônimos dentro do mesmo lote (ex.: dois "João Silva"
// viram "Joao_Silva.pdf" e "Joao_Silva_2.pdf").
func nomeArquivoUnico(nome string, usados map[string]int) string {
	base := sanitizeNome(nome)
	usados[base]++
	if usados[base] == 1 {
		return base
	}
	return fmt.Sprintf("%s_%d", base, usados[base])
}

// sanitizeNome monta um nome de arquivo seguro a partir do nome do
// funcionário — ver frequencia.RemoverAcentos pra por que passa por lá
// primeiro (sem isso, letra acentuada some em vez de virar o equivalente
// sem acento).
func sanitizeNome(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range frequencia.RemoverAcentos(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			out = append(out, r)
		case r == ' ':
			out = append(out, '_')
		}
	}
	if len(out) == 0 {
		return "funcionario"
	}
	return string(out)
}

// ListZip lista os lotes já gerados — qualquer papel autenticado.
func (h *FrequenciaHandler) ListZip(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := parseIntDefault(q.Get("limit"), 50)
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset := parseIntDefault(q.Get("offset"), 0)

	items, total, err := h.arquivosZip.List(r.Context(), repository.ArquivoZipFilter{
		Mes: q.Get("mes"), Ano: q.Get("ano"), Setor: q.Get("secretaria_lotacao"),
		Limit: limit, Offset: offset,
	})
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar lotes")
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

// DownloadZip serve um lote já gerado pelo id — qualquer papel autenticado.
func (h *FrequenciaHandler) DownloadZip(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	arquivo, err := h.arquivosZip.FindByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "lote não encontrado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar lote")
		return
	}
	data, err := h.storage.Read(arquivo.CaminhoZip)
	if err != nil {
		response.ServerError(w, r, err, "erro ao ler arquivo do lote")
		return
	}

	setor := "geral"
	if arquivo.Setor != nil && *arquivo.Setor != "" {
		setor = *arquivo.Setor
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="frequencia_%s_%s.zip"`, setor, arquivo.Mes))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
