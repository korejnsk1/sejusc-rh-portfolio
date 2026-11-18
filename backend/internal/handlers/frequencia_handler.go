package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"sejuscrh-v4/backend/internal/audit"
	"sejuscrh-v4/backend/internal/frequencia"
	"sejuscrh-v4/backend/internal/models"
	"sejuscrh-v4/backend/internal/repository"
	"sejuscrh-v4/backend/pkg/response"
)

// FrequenciaHandler gera e serve as folhas de frequência (PDF individual)
// e os lotes por setor (ZIP), tanto de funcionário quanto de estagiário —
// ver internal/frequencia pra geração em si.
type FrequenciaHandler struct {
	funcionarios          *repository.FuncionarioRepository
	estagiarios           *repository.EstagiarioRepository
	feriados              *repository.FeriadoRepository
	ferias                *repository.FeriasRepository
	feriasEstagiario      *repository.EstagiarioFeriasRepository
	arquivosPDF           *repository.ArquivoPDFRepository
	arquivosPDFEstagiario *repository.ArquivoPDFEstagiarioRepository
	arquivosZip           *repository.ArquivoZipRepository
	setores               *repository.SetorRepository
	storage               *frequencia.Storage
	audit                 *audit.Logger
}

func NewFrequenciaHandler(
	funcionarios *repository.FuncionarioRepository,
	estagiarios *repository.EstagiarioRepository,
	feriados *repository.FeriadoRepository,
	ferias *repository.FeriasRepository,
	feriasEstagiario *repository.EstagiarioFeriasRepository,
	arquivosPDF *repository.ArquivoPDFRepository,
	arquivosPDFEstagiario *repository.ArquivoPDFEstagiarioRepository,
	arquivosZip *repository.ArquivoZipRepository,
	setores *repository.SetorRepository,
	storage *frequencia.Storage,
	auditLogger *audit.Logger,
) *FrequenciaHandler {
	return &FrequenciaHandler{
		funcionarios: funcionarios, estagiarios: estagiarios, feriados: feriados, ferias: ferias,
		feriasEstagiario: feriasEstagiario,
		arquivosPDF:      arquivosPDF, arquivosPDFEstagiario: arquivosPDFEstagiario,
		arquivosZip: arquivosZip,
		setores:     setores,
		storage:     storage, audit: auditLogger,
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

// recorteFromQuery lê ?dia_inicio= e ?dia_fim= (opcionais) — intervalo de
// dias dentro do mês `mes`/`ano` pra gerar a folha só de uma parte do mês.
// Sem nenhum dos dois → Recorte{} (período padrão: mês inteiro pra
// funcionário, "21 a 20" pra estagiário). Só um dos dois → o outro assume
// o primeiro/último dia do mês.
func recorteFromQuery(r *http.Request, ano, mes int) (frequencia.Recorte, error) {
	q := r.URL.Query()
	rawIni, rawFim := q.Get("dia_inicio"), q.Get("dia_fim")
	if rawIni == "" && rawFim == "" {
		return frequencia.Recorte{}, nil
	}
	ini, fim := 1, frequencia.UltimoDiaDoMes(ano, mes)
	if rawIni != "" {
		v, err := strconv.Atoi(rawIni)
		if err != nil {
			return frequencia.Recorte{}, fmt.Errorf("dia_inicio inválido")
		}
		ini = v
	}
	if rawFim != "" {
		v, err := strconv.Atoi(rawFim)
		if err != nil {
			return frequencia.Recorte{}, fmt.Errorf("dia_fim inválido")
		}
		fim = v
	}
	return frequencia.NovoRecorte(ano, mes, ini, fim)
}

// recorteFuncionarioFromQuery espelha recorteFromQuery, mas normaliza um
// recorte que cobre o mês inteiro pra Recorte{} — na folha de funcionário
// (mês calendário) os dois são a mesma folha, então devem cair no mesmo
// arquivo e no mesmo cabeçalho ("MÊS: ..."). Estagiário não normaliza:
// lá 1..fim do mês é diferente do período padrão "21 a 20".
func recorteFuncionarioFromQuery(r *http.Request, ano, mes int) (frequencia.Recorte, error) {
	recorte, err := recorteFromQuery(r, ano, mes)
	if err != nil {
		return recorte, err
	}
	if recorte.MesInteiro(ano, mes) {
		return frequencia.Recorte{}, nil
	}
	return recorte, nil
}

// descricaoPeriodoFuncionario monta o texto usado no audit log: "11/2026"
// ou "05/11 a 15/11/2026".
func descricaoPeriodoFuncionario(ano, mes int, recorte frequencia.Recorte) string {
	if recorte.Vazio() {
		return fmt.Sprintf("%02d/%d", mes, ano)
	}
	return fmt.Sprintf("%s/%d", recorte.Label(mes), ano)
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

// feriadosDoPeriodo espelha feriadosDoAno, mas pra um intervalo [inicio,
// fim] que pode atravessar até dois anos calendário — o período "21 a
// 20" de estagiário cruza o ano quando começa em dezembro (21/dez a
// 20/jan). Busca feriados de cada ano distinto tocado pelo intervalo e
// mescla.
func (h *FrequenciaHandler) feriadosDoPeriodo(r *http.Request, inicio, fim time.Time) (feriados, pontosFacultativos []time.Time, err error) {
	anos := []int{inicio.Year()}
	if fim.Year() != inicio.Year() {
		anos = append(anos, fim.Year())
	}
	for _, ano := range anos {
		f, pf, err := h.feriadosDoAno(r, ano)
		if err != nil {
			return nil, nil, err
		}
		feriados = append(feriados, f...)
		pontosFacultativos = append(pontosFacultativos, pf...)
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

func estagiarioInfo(e *models.Estagiario) frequencia.EstagiarioInfo {
	info := frequencia.EstagiarioInfo{
		Nome:           e.Nome,
		HorarioEntrada: frequencia.FormatarHorario(e.HorarioEntrada),
		HorarioSaida:   frequencia.FormatarHorario(e.HorarioSaida),
	}
	if e.Horario != nil {
		info.Horario = *e.Horario
	}
	if e.Cargo != nil {
		info.Cargo = *e.Cargo
	}
	if e.SecretariaLotacao != nil {
		info.SecretariaLotacao = *e.SecretariaLotacao
	}
	return info
}

// recessoRange devolve os ponteiros *time.Time (ou nil) de
// recesso_inicio/recesso_final de um estagiário, prontos pra
// frequencia.MontarDiasDoPeriodo — nil quando o campo está ausente, nunca
// um *time.Time zero-value.
func recessoRange(e *models.Estagiario) (inicio, fim *time.Time) {
	if e.RecessoInicio != nil && !e.RecessoInicio.IsZero() {
		inicio = &e.RecessoInicio.Time
	}
	if e.RecessoFinal != nil && !e.RecessoFinal.IsZero() {
		fim = &e.RecessoFinal.Time
	}
	return inicio, fim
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
	recorte, err := recorteFuncionarioFromQuery(r, ano, mes)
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

	pdfBytes, err := h.gerarPDFBytes(r, funcionario, ano, mes, recorte)
	if err != nil {
		response.ServerError(w, r, err, "erro ao gerar folha de frequência")
		return
	}

	caminho := frequencia.PathPDF(funcionarioID, ano, mes, recorte)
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
		fmt.Sprintf("folha de %s gerada para %s", descricaoPeriodoFuncionario(ano, mes, recorte), funcionario.Nome), nil)
	response.JSON(w, http.StatusCreated, map[string]any{"id": id, "caminho": caminho})
}

// gerarPDFBytes monta a folha do mês inteiro (recorte vazio) ou só dos
// dias do recorte — nesse caso o cabeçalho mostra "PERÍODO: DD/MM a
// DD/MM" em vez do nome do mês.
func (h *FrequenciaHandler) gerarPDFBytes(r *http.Request, funcionario *models.Funcionario, ano, mes int, recorte frequencia.Recorte) ([]byte, error) {
	feriados, pontosFacultativos, err := h.feriadosDoAno(r, ano)
	if err != nil {
		return nil, fmt.Errorf("buscar feriados: %w", err)
	}
	ferias, err := h.feriasDoMes(r, funcionario.ID, ano, mes)
	if err != nil {
		return nil, fmt.Errorf("buscar férias: %w", err)
	}
	if recorte.Vazio() {
		dias := frequencia.MontarDiasDoMesComFerias(ano, mes, feriados, pontosFacultativos, ferias)
		return frequencia.GerarFolhaFrequencia(funcionarioInfo(funcionario), ano, mes, dias)
	}
	inicio, fim := recorte.Datas(ano, mes)
	dias := frequencia.MontarDiasDoIntervaloComFerias(inicio, fim, feriados, pontosFacultativos, ferias)
	return frequencia.GerarFolhaFrequenciaPeriodo(funcionarioInfo(funcionario), ano, mes, recorte.Label(mes), dias)
}

// feriasDoMes devolve os intervalos de funcionario_ferias do funcionário
// que se sobrepõem ao mês/ano da folha — só os registros com
// data_inicio/data_fim preenchidas contam (registros antigos, só com
// periodo_aquisicao/periodo_utilizacao em texto livre, são ignorados aqui;
// ver comentário em models.FuncionarioFerias).
func (h *FrequenciaHandler) feriasDoMes(r *http.Request, funcionarioID int64, ano, mes int) ([]frequencia.Intervalo, error) {
	registros, err := h.ferias.ListByFuncionario(r.Context(), funcionarioID)
	if err != nil {
		return nil, err
	}
	primeiroDia := time.Date(ano, time.Month(mes), 1, 0, 0, 0, 0, time.UTC)
	ultimoDia := primeiroDia.AddDate(0, 1, -1)

	var intervalos []frequencia.Intervalo
	for _, f := range registros {
		if f.DataInicio == nil || f.DataInicio.IsZero() || f.DataFim == nil || f.DataFim.IsZero() {
			continue
		}
		if f.DataFim.Time.Before(primeiroDia) || f.DataInicio.Time.After(ultimoDia) {
			continue
		}
		intervalos = append(intervalos, frequencia.Intervalo{Inicio: f.DataInicio.Time, Fim: f.DataFim.Time, Situacao: situacaoDoTipoFerias(f.Tipo)})
	}
	return intervalos, nil
}

// situacaoDoTipoFerias mapeia o campo Tipo de FuncionarioFerias/
// EstagiarioFerias (ver models.TipoFeriasValido) pra Situacao
// correspondente na grade da folha.
func situacaoDoTipoFerias(tipo string) frequencia.Situacao {
	switch tipo {
	case "licenca_maternidade":
		return frequencia.SituacaoLicencaMaternidade
	case "licenca_paternidade":
		return frequencia.SituacaoLicencaPaternidade
	case "licenca_medica":
		return frequencia.SituacaoLicencaMedica
	case "licenca_especial":
		return frequencia.SituacaoLicencaEspecial
	default:
		return frequencia.SituacaoFerias
	}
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

	recorte, err := recorteFuncionarioFromQuery(r, ano, mes)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	caminho := frequencia.PathPDF(funcionarioID, ano, mes, recorte)
	if !h.storage.Exists(caminho) {
		response.Error(w, http.StatusNotFound, "folha ainda não gerada para esse período — peça a um admin/rh pra gerar primeiro")
		return
	}
	data, err := h.storage.Read(caminho)
	if err != nil {
		response.ServerError(w, r, err, "erro ao ler folha de frequência")
		return
	}

	nomeArquivo := fmt.Sprintf("frequencia_%d_%04d-%02d%s.pdf", funcionarioID, ano, mes, recorte.Sufixo())
	if funcionario, err := h.funcionarios.FindByID(r.Context(), funcionarioID); err == nil {
		nomeArquivo = fmt.Sprintf("frequencia_%s_%04d-%02d%s.pdf", sanitizeNome(funcionario.Nome), ano, mes, recorte.Sufixo())
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nomeArquivo))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// periodoLabelEstagiario formata "21/MM a 20/MM" (sem ano) — mesmo
// formato usado pelo V3 (converte_estagiario.py: periodo_formatado).
func periodoLabelEstagiario(mes int) string {
	mesFim := mes + 1
	if mesFim > 12 {
		mesFim = 1
	}
	return fmt.Sprintf("21/%02d a 20/%02d", mes, mesFim)
}

// periodoEstagiario resolve o intervalo e o rótulo da folha de
// estagiário: sem recorte, o período padrão "21 a 20" que começa em
// `mes`/`ano` (ver frequencia.PeriodoEstagiario); com recorte, só os dias
// escolhidos dentro do mês calendário `mes`/`ano`.
func periodoEstagiario(ano, mes int, recorte frequencia.Recorte) (inicio, fim time.Time, label string) {
	if recorte.Vazio() {
		inicio, fim = frequencia.PeriodoEstagiario(ano, mes)
		return inicio, fim, periodoLabelEstagiario(mes)
	}
	inicio, fim = recorte.Datas(ano, mes)
	return inicio, fim, recorte.Label(mes)
}

// GerarPDFEstagiario espelha GerarPDF, mas pro período "21 a 20" de
// estagiário (ver frequencia.PeriodoEstagiario) — admin/rh.
func (h *FrequenciaHandler) GerarPDFEstagiario(w http.ResponseWriter, r *http.Request) {
	estagiarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	ano, mes, err := anoMesFromQuery(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	recorte, err := recorteFromQuery(r, ano, mes)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	estagiario, err := h.estagiarios.FindByID(r.Context(), estagiarioID)
	if errors.Is(err, repository.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "estagiário não encontrado")
		return
	}
	if err != nil {
		response.ServerError(w, r, err, "erro ao buscar estagiário")
		return
	}

	pdfBytes, err := h.gerarPDFBytesEstagiario(r, estagiario, ano, mes, recorte)
	if err != nil {
		response.ServerError(w, r, err, "erro ao gerar folha de frequência")
		return
	}

	caminho := frequencia.PathPDFEstagiario(estagiarioID, ano, mes, recorte)
	if err := h.storage.Save(caminho, pdfBytes); err != nil {
		response.ServerError(w, r, err, "erro ao salvar folha de frequência")
		return
	}
	id, err := h.arquivosPDFEstagiario.Create(r.Context(), &models.ArquivoPDFEstagiario{EstagiarioID: estagiarioID, CaminhoPDF: caminho})
	if err != nil {
		response.ServerError(w, r, err, "erro ao registrar folha de frequência")
		return
	}

	_, _, label := periodoEstagiario(ano, mes, recorte)
	h.audit.Log(r, "criar", "frequencia_pdf_estagiario", &id,
		fmt.Sprintf("folha do período %s/%d gerada para %s", label, ano, estagiario.Nome), nil)
	response.JSON(w, http.StatusCreated, map[string]any{"id": id, "caminho": caminho})
}

func (h *FrequenciaHandler) gerarPDFBytesEstagiario(r *http.Request, estagiario *models.Estagiario, ano, mes int, recorte frequencia.Recorte) ([]byte, error) {
	inicio, fim, label := periodoEstagiario(ano, mes, recorte)
	feriados, pontosFacultativos, err := h.feriadosDoPeriodo(r, inicio, fim)
	if err != nil {
		return nil, fmt.Errorf("buscar feriados: %w", err)
	}
	recessoInicio, recessoFinal := recessoRange(estagiario)
	ferias, err := h.feriasEstagiarioNoIntervalo(r, estagiario.ID, inicio, fim)
	if err != nil {
		return nil, fmt.Errorf("buscar férias: %w", err)
	}
	dias := frequencia.MontarDiasDoPeriodoComFerias(inicio, fim, feriados, pontosFacultativos, recessoInicio, recessoFinal, ferias)
	return frequencia.GerarFolhaFrequenciaEstagiario(estagiarioInfo(estagiario), label, ano, dias)
}

// feriasEstagiarioNoIntervalo espelha feriasDoMes (funcionário), mas pro
// intervalo "21 a 20" de estagiário (arbitrário, não um mês calendário) —
// devolve os registros de estagiario_ferias que se sobrepõem a
// [inicio, fim].
func (h *FrequenciaHandler) feriasEstagiarioNoIntervalo(r *http.Request, estagiarioID int64, inicio, fim time.Time) ([]frequencia.Intervalo, error) {
	registros, err := h.feriasEstagiario.ListByEstagiario(r.Context(), estagiarioID)
	if err != nil {
		return nil, err
	}
	var intervalos []frequencia.Intervalo
	for _, f := range registros {
		if f.DataInicio == nil || f.DataInicio.IsZero() || f.DataFim == nil || f.DataFim.IsZero() {
			continue
		}
		if f.DataFim.Time.Before(inicio) || f.DataInicio.Time.After(fim) {
			continue
		}
		intervalos = append(intervalos, frequencia.Intervalo{Inicio: f.DataInicio.Time, Fim: f.DataFim.Time, Situacao: situacaoDoTipoFerias(f.Tipo)})
	}
	return intervalos, nil
}

// DownloadPDFEstagiario espelha DownloadPDF.
func (h *FrequenciaHandler) DownloadPDFEstagiario(w http.ResponseWriter, r *http.Request) {
	estagiarioID, err := parseIDParam(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "id inválido")
		return
	}
	ano, mes, err := anoMesFromQuery(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	recorte, err := recorteFromQuery(r, ano, mes)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	caminho := frequencia.PathPDFEstagiario(estagiarioID, ano, mes, recorte)
	if !h.storage.Exists(caminho) {
		response.Error(w, http.StatusNotFound, "folha ainda não gerada para esse período — peça a um admin/rh pra gerar primeiro")
		return
	}
	data, err := h.storage.Read(caminho)
	if err != nil {
		response.ServerError(w, r, err, "erro ao ler folha de frequência")
		return
	}

	nomeArquivo := fmt.Sprintf("frequencia_estagiario_%d_%04d-%02d%s.pdf", estagiarioID, ano, mes, recorte.Sufixo())
	if estagiario, err := h.estagiarios.FindByID(r.Context(), estagiarioID); err == nil {
		nomeArquivo = fmt.Sprintf("frequencia_%s_%04d-%02d%s.pdf", sanitizeNome(estagiario.Nome), ano, mes, recorte.Sufixo())
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nomeArquivo))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// GerarZipEstagiario espelha GerarZip, empacotando as folhas de todos os
// estagiários ativos de uma lotação num único ZIP — admin/rh.
func (h *FrequenciaHandler) GerarZipEstagiario(w http.ResponseWriter, r *http.Request) {
	ano, mes, err := anoMesFromQuery(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	recorte, err := recorteFromQuery(r, ano, mes)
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

	estagiarios, _, err := h.estagiarios.List(r.Context(), repository.EstagiarioFilter{
		SetorID: setorID, Status: "ativo", Limit: 5000,
	})
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar estagiários da lotação")
		return
	}
	if len(estagiarios) == 0 {
		response.Error(w, http.StatusNotFound, "nenhum estagiário ativo encontrado nessa lotação")
		return
	}

	arquivos := make([]frequencia.ArquivoNoZip, 0, len(estagiarios))
	usados := map[string]int{}
	for _, e := range estagiarios {
		pdfBytes, err := h.gerarPDFBytesEstagiario(r, e, ano, mes, recorte)
		if err != nil {
			response.ServerError(w, r, err, "erro ao gerar folha de "+e.Nome)
			return
		}
		caminho := frequencia.PathPDFEstagiario(e.ID, ano, mes, recorte)
		if err := h.storage.Save(caminho, pdfBytes); err != nil {
			response.ServerError(w, r, err, "erro ao salvar folha de "+e.Nome)
			return
		}
		if _, err := h.arquivosPDFEstagiario.Create(r.Context(), &models.ArquivoPDFEstagiario{EstagiarioID: e.ID, CaminhoPDF: caminho}); err != nil {
			response.ServerError(w, r, err, "erro ao registrar folha de "+e.Nome)
			return
		}

		nome := nomeArquivoUnico(e.Nome, usados) + ".pdf"
		arquivos = append(arquivos, frequencia.ArquivoNoZip{NomeArquivo: nome, Conteudo: pdfBytes})
	}

	zipBytes, err := frequencia.MontarZip(arquivos)
	if err != nil {
		response.ServerError(w, r, err, "erro ao montar zip")
		return
	}

	caminhoZip := frequencia.PathZipEstagiario(setor, ano, mes, recorte)
	if err := h.storage.Save(caminhoZip, zipBytes); err != nil {
		response.ServerError(w, r, err, "erro ao salvar zip")
		return
	}

	// tipo="frequencia_estagiario" (em vez de "frequencia") distingue
	// este lote do de funcionário na mesma listagem (GET /frequencia/zip
	// — ver ArquivoZip.Tipo, já existia na tabela sem handler nenhum
	// setando um valor diferente de "frequencia" até agora).
	tipo := "frequencia_estagiario"
	_, _, mesStr := periodoEstagiario(ano, mes, recorte)
	anoStr := fmt.Sprintf("%d", ano)
	nome := fmt.Sprintf("Frequência Estagiários %s - %s/%d", setor, mesStr, ano)
	id, err := h.arquivosZip.Create(r.Context(), &models.ArquivoZip{
		Mes: mesStr, Ano: &anoStr, Setor: &setor, Tipo: &tipo, Nome: &nome, CaminhoZip: caminhoZip,
	})
	if err != nil {
		response.ServerError(w, r, err, "erro ao registrar zip")
		return
	}

	h.audit.Log(r, "criar", "frequencia_zip_estagiario", &id,
		fmt.Sprintf("lote do período %s/%d gerado para %s (%d estagiários)", mesStr, ano, setor, len(estagiarios)), nil)
	response.JSON(w, http.StatusCreated, map[string]any{"id": id, "caminho": caminhoZip, "total_estagiarios": len(estagiarios)})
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
	recorte, err := recorteFuncionarioFromQuery(r, ano, mes)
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
		pdfBytes, err := h.gerarPDFBytes(r, f, ano, mes, recorte)
		if err != nil {
			response.ServerError(w, r, err, "erro ao gerar folha de "+f.Nome)
			return
		}
		caminho := frequencia.PathPDF(f.ID, ano, mes, recorte)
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

	caminhoZip := frequencia.PathZip(setor, ano, mes, recorte)
	if err := h.storage.Save(caminhoZip, zipBytes); err != nil {
		response.ServerError(w, r, err, "erro ao salvar zip")
		return
	}

	tipo := "frequencia"
	// Sem recorte: "11" (mês), como sempre foi. Com recorte: "05/11 a
	// 15/11" — mesmo formato do lote de estagiário.
	mesStr := fmt.Sprintf("%02d", mes)
	if !recorte.Vazio() {
		mesStr = recorte.Label(mes)
	}
	anoStr := fmt.Sprintf("%d", ano)
	nome := fmt.Sprintf("Frequência %s - %s/%d", setor, mesStr, ano)
	id, err := h.arquivosZip.Create(r.Context(), &models.ArquivoZip{
		Mes: mesStr, Ano: &anoStr, Setor: &setor, Tipo: &tipo, Nome: &nome, CaminhoZip: caminhoZip,
	})
	if err != nil {
		response.ServerError(w, r, err, "erro ao registrar zip")
		return
	}

	h.audit.Log(r, "criar", "frequencia_zip", &id,
		fmt.Sprintf("lote de %s gerado para %s (%d funcionários)", descricaoPeriodoFuncionario(ano, mes, recorte), setor, len(funcionarios)), nil)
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
	limit, offset := paginationParams(q, 50, 200)

	items, total, err := h.arquivosZip.List(r.Context(), repository.ArquivoZipFilter{
		Mes: q.Get("mes"), Ano: q.Get("ano"), Setor: q.Get("secretaria_lotacao"),
		Limit: limit, Offset: offset,
	})
	if err != nil {
		response.ServerError(w, r, err, "erro ao listar lotes")
		return
	}
	response.Paginated(w, http.StatusOK, items, total)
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
	// arquivo.Mes pode ser um período ("05/11 a 15/11") — barra/espaço não
	// podem ir crus no nome do arquivo.
	mesArquivo := strings.NewReplacer("/", "-", " ", "_").Replace(arquivo.Mes)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="frequencia_%s_%s.zip"`, setor, mesArquivo))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
