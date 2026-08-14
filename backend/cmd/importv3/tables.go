package main

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

// ============================================================================
// usuarios
// ============================================================================

type v3Usuario struct {
	ID              int64          `db:"id"`
	Nome            string         `db:"nome"`
	Matricula       sql.NullString `db:"matricula"`
	Role            string         `db:"role"`
	Cargo           sql.NullString `db:"cargo"`
	PrimeiroAcesso  int64          `db:"primeiro_acesso"`
	Termo           int64          `db:"termo"`
	DataTermoAceito sql.NullTime   `db:"data_termo_aceito"`
	CPF             sql.NullString `db:"cpf"`
}

type usuarioAlvo struct {
	ID              int64      `db:"id"`
	Nome            string     `db:"nome"`
	Matricula       string     `db:"matricula"`
	PasswordHash    string     `db:"password_hash"`
	Role            string     `db:"role"`
	Cargo           *string    `db:"cargo"`
	CPFEnc          *string    `db:"cpf_enc"`
	CPFHash         *string    `db:"cpf_hash"`
	PrimeiroAcesso  bool       `db:"primeiro_acesso"`
	TermoAceito     bool       `db:"termo_aceito"`
	DataTermoAceito *time.Time `db:"data_termo_aceito"`
	Ativo           bool       `db:"ativo"`
}

// importUsuarios migra a tabela usuarios e devolve o conjunto de IDs
// originais importados (usado para "nulificar" com segurança as FKs
// cadastrado_por de funcionarios/estagiarios que apontariam para um
// usuário que não existe mais no destino).
func (imp *importer) importUsuarios(tx *sqlx.Tx) (map[int64]bool, error) {
	var rows []v3Usuario
	err := imp.src.Select(&rows, `
		SELECT id, nome, matricula, role, cargo, primeiro_acesso, termo, data_termo_aceito, cpf
		FROM usuarios`)
	if err != nil {
		return nil, fmt.Errorf("lendo origem: %w", err)
	}

	ids := make(map[int64]bool, len(rows))
	const query = `
		INSERT INTO usuarios
			(id, nome, matricula, password_hash, role, cargo, cpf_enc, cpf_hash,
			 primeiro_acesso, termo_aceito, data_termo_aceito, ativo)
		VALUES
			(:id, :nome, :matricula, :password_hash, :role, :cargo, :cpf_enc, :cpf_hash,
			 :primeiro_acesso, :termo_aceito, :data_termo_aceito, :ativo)`

	for _, v := range rows {
		cpfEnc, cpfHash, err := imp.cpfEncAndHash("usuarios", v.ID, v.CPF)
		if err != nil {
			return nil, err
		}
		matricula := normalizarMatricula(v.ID, v.Matricula)
		senhaHash, err := imp.novaSenhaHash(v.Nome, matricula)
		if err != nil {
			return nil, fmt.Errorf("gerando senha de usuario#%d: %w", v.ID, err)
		}
		alvo := usuarioAlvo{
			ID:              v.ID,
			Nome:            v.Nome,
			Matricula:       matricula,
			PasswordHash:    senhaHash,
			Role:            mapRoleUsuario(v.Role),
			Cargo:           nullStrPtr(v.Cargo),
			CPFEnc:          cpfEnc,
			CPFHash:         cpfHash,
			PrimeiroAcesso:  true, // sempre força troca de senha — ver novaSenhaHash
			TermoAceito:     v.Termo != 0,
			DataTermoAceito: nullTimePtr(v.DataTermoAceito),
			Ativo:           true,
		}
		if _, err := tx.NamedExec(query, alvo); err != nil {
			return nil, fmt.Errorf("inserindo usuario#%d: %w", v.ID, err)
		}
		ids[v.ID] = true
	}
	return ids, nil
}

// ============================================================================
// funcionarios
// ============================================================================

type v3Funcionario struct {
	ID                   int64          `db:"id"`
	SecretariaLotacao    sql.NullString `db:"secretaria_lotacao"`
	Vinculo              sql.NullString `db:"vinculo"`
	Curso                sql.NullString `db:"curso"`
	PDC                  int64          `db:"pdc"`
	Nome                 string         `db:"nome"`
	Matricula            sql.NullString `db:"matricula"`
	Cargo                sql.NullString `db:"cargo"`
	Funcao               sql.NullString `db:"funcao"`
	HorarioEntrada       sql.NullString `db:"horarioentrada"`
	HorarioSaida         sql.NullString `db:"horariosaida"`
	FeriasInicio         sql.NullTime   `db:"feriasinicio"`
	FeriasFinal          sql.NullTime   `db:"feriasfinal"`
	Horario              sql.NullString `db:"horario"`
	Status               sql.NullString `db:"status"`
	DataNascimento       sql.NullTime   `db:"data_nascimento"`
	Sexo                 sql.NullString `db:"sexo"`
	EstadoCivil          sql.NullString `db:"estado_civil"`
	Naturalidade         sql.NullString `db:"naturalidade"`
	Nacionalidade        sql.NullString `db:"nacionalidade"`
	Identidade           sql.NullString `db:"identidade"`
	TituloEleitor        sql.NullString `db:"titulo_eleitor"`
	CPF                  sql.NullString `db:"cpf"`
	PIS                  sql.NullString `db:"pis"`
	RG                   sql.NullString `db:"rg"`
	Estado               sql.NullString `db:"estado"`
	DataAdmissao         sql.NullTime   `db:"data_admissao"`
	Endereco             sql.NullString `db:"endereco"`
	NomePai              sql.NullString `db:"nome_pai"`
	NomeMae              sql.NullString `db:"nome_mae"`
	ServicoMilitar       sql.NullString `db:"servico_militar"`
	CarteiraProfissional sql.NullString `db:"carteira_profissional"`
	DataPosse            sql.NullTime   `db:"data_posse"`
	DataPublicacao       sql.NullTime   `db:"data_publicacao"`
	DataDesligamento     sql.NullTime   `db:"data_desligamento"`
	InicioAtividades     sql.NullTime   `db:"inicio_atividades"`
	DescansoSemanal      sql.NullString `db:"descanso_semanal"`
	VencimentoOuSalario  sql.NullString `db:"vencimento_ou_salario"`
	CadastradoPor        sql.NullInt64  `db:"cadastrado_por"`
	OutrasAnotacoes      sql.NullString `db:"outras_anotacoes"`
	Raca                 sql.NullString `db:"raca"`
	TipoSanguineo        sql.NullString `db:"tipo_sanguineo"`
	OrgaoEmissor         sql.NullString `db:"orgao_emissor"`
	Telefone             sql.NullString `db:"telefone"`
	ZonaSecao            sql.NullString `db:"zona_secao"`
	ContatoEmergencia    sql.NullString `db:"contato_emergencia"`
	PDCTipo              sql.NullString `db:"pdc_tipo"`
	DataNomeacao         sql.NullTime   `db:"data_nomeacao"`
	DoeNomeacao          sql.NullString `db:"doe_nomeacao"`
	CargaHoraria         sql.NullString `db:"carga_horaria"`
	DoeDesligamento      sql.NullString `db:"doe_desligamento"`
}

type funcionarioAlvo struct {
	ID                      int64      `db:"id"`
	Nome                    string     `db:"nome"`
	Matricula               *string    `db:"matricula"`
	Vinculo                 *string    `db:"vinculo"`
	Cargo                   *string    `db:"cargo"`
	Funcao                  *string    `db:"funcao"`
	SetorID                 *int64     `db:"setor_id"`
	Status                  string     `db:"status"`
	HorarioEntrada          *string    `db:"horario_entrada"`
	HorarioSaida            *string    `db:"horario_saida"`
	CargaHoraria            *string    `db:"carga_horaria"`
	DescansoSemanal         *string    `db:"descanso_semanal"`
	CPFEnc                  *string    `db:"cpf_enc"`
	CPFHash                 *string    `db:"cpf_hash"`
	RGEnc                   *string    `db:"rg_enc"`
	OrgaoEmissorEnc         *string    `db:"orgao_emissor_enc"`
	PISEnc                  *string    `db:"pis_enc"`
	TituloEleitorEnc        *string    `db:"titulo_eleitor_enc"`
	ZonaSecaoEnc            *string    `db:"zona_secao_enc"`
	EnderecoEnc             *string    `db:"endereco_enc"`
	TelefoneEnc             *string    `db:"telefone_enc"`
	ContatoEmergenciaEnc    *string    `db:"contato_emergencia_enc"`
	NomePaiEnc              *string    `db:"nome_pai_enc"`
	NomeMaeEnc              *string    `db:"nome_mae_enc"`
	CarteiraProfissionalEnc *string    `db:"carteira_profissional_enc"`
	VencimentoSalarioEnc    *string    `db:"vencimento_salario_enc"`
	DataNascimento          *time.Time `db:"data_nascimento"`
	Sexo                    *string    `db:"sexo"`
	EstadoCivil             *string    `db:"estado_civil"`
	Naturalidade            *string    `db:"naturalidade"`
	Nacionalidade           *string    `db:"nacionalidade"`
	Raca                    *string    `db:"raca"`
	TipoSanguineo           *string    `db:"tipo_sanguineo"`
	Estado                  *string    `db:"estado"`
	ServicoMilitar          *string    `db:"servico_militar"`
	Curso                   *string    `db:"curso"`
	PDC                     bool       `db:"pdc"`
	PDCTipo                 *string    `db:"pdc_tipo"`
	OutrasAnotacoes         *string    `db:"outras_anotacoes"`
	DataAdmissao            *time.Time `db:"data_admissao"`
	DataPosse               *time.Time `db:"data_posse"`
	DataPublicacao          *time.Time `db:"data_publicacao"`
	DataNomeacao            *time.Time `db:"data_nomeacao"`
	DoeNomeacao             *string    `db:"doe_nomeacao"`
	InicioAtividades        *time.Time `db:"inicio_atividades"`
	DataDesligamento        *time.Time `db:"data_desligamento"`
	DoeDesligamento         *string    `db:"doe_desligamento"`
	FeriasInicio            *time.Time `db:"ferias_inicio"`
	FeriasFinal             *time.Time `db:"ferias_final"`
	CadastradoPor           *int64     `db:"cadastrado_por"`
}

// importFuncionarios migra funcionarios e devolve o conjunto de IDs
// originais importados (usado por beneficiarios/ferias/transferencias,
// que referenciam funcionario_id).
func (imp *importer) importFuncionarios(tx *sqlx.Tx, usuarioIDs map[int64]bool) (map[int64]bool, error) {
	var rows []v3Funcionario
	err := imp.src.Select(&rows, `
		SELECT
			id, secretaria_lotacao, vinculo, curso, COALESCE(pdc,0) AS pdc, nome, matricula,
			cargo, funcao, horarioentrada, horariosaida, feriasinicio, feriasfinal, horario,
			status, data_nascimento, sexo, estado_civil, naturalidade, nacionalidade,
			identidade, titulo_eleitor, cpf, pis, rg, estado, data_Admissao AS data_admissao,
			endereco, nome_pai, nome_mae, servico_militar, carteira_profissional, data_posse,
			data_publicacao, data_desligamento, inicio_atividades, descanso_semanal,
			vencimento_ou_salario, cadastrado_por, outras_anotacoes, raca, tipo_sanguineo,
			orgao_emissor, telefone, zona_secao, contato_emergencia, pdc_tipo, data_nomeacao,
			doe_nomeacao, carga_horaria, doe_desligamento
		FROM funcionarios`)
	if err != nil {
		return nil, fmt.Errorf("lendo origem: %w", err)
	}

	ids := make(map[int64]bool, len(rows))
	const query = `
		INSERT INTO funcionarios
			(id, nome, matricula, vinculo, cargo, funcao, setor_id, status,
			 horario_entrada, horario_saida, carga_horaria, descanso_semanal,
			 cpf_enc, cpf_hash, rg_enc, orgao_emissor_enc, pis_enc, titulo_eleitor_enc,
			 zona_secao_enc, endereco_enc, telefone_enc, contato_emergencia_enc,
			 nome_pai_enc, nome_mae_enc, carteira_profissional_enc, vencimento_salario_enc,
			 data_nascimento, sexo, estado_civil, naturalidade, nacionalidade, raca,
			 tipo_sanguineo, estado, servico_militar, curso, pdc, pdc_tipo, outras_anotacoes,
			 data_admissao, data_posse, data_publicacao, data_nomeacao, doe_nomeacao,
			 inicio_atividades, data_desligamento, doe_desligamento, ferias_inicio,
			 ferias_final, cadastrado_por)
		VALUES
			(:id, :nome, :matricula, :vinculo, :cargo, :funcao, :setor_id, :status,
			 :horario_entrada, :horario_saida, :carga_horaria, :descanso_semanal,
			 :cpf_enc, :cpf_hash, :rg_enc, :orgao_emissor_enc, :pis_enc, :titulo_eleitor_enc,
			 :zona_secao_enc, :endereco_enc, :telefone_enc, :contato_emergencia_enc,
			 :nome_pai_enc, :nome_mae_enc, :carteira_profissional_enc, :vencimento_salario_enc,
			 :data_nascimento, :sexo, :estado_civil, :naturalidade, :nacionalidade, :raca,
			 :tipo_sanguineo, :estado, :servico_militar, :curso, :pdc, :pdc_tipo, :outras_anotacoes,
			 :data_admissao, :data_posse, :data_publicacao, :data_nomeacao, :doe_nomeacao,
			 :inicio_atividades, :data_desligamento, :doe_desligamento, :ferias_inicio,
			 :ferias_final, :cadastrado_por)`

	for _, v := range rows {
		cpfEnc, cpfHash, err := imp.cpfEncAndHash("funcionarios", v.ID, v.CPF)
		if err != nil {
			return nil, err
		}
		rgEnc, err := imp.encPtr(pickNonEmpty(v.RG, v.Identidade))
		if err != nil {
			return nil, err
		}
		orgaoEmissorEnc, err := imp.encPtr(v.OrgaoEmissor)
		if err != nil {
			return nil, err
		}
		pisEnc, err := imp.encPtr(v.PIS)
		if err != nil {
			return nil, err
		}
		tituloEleitorEnc, err := imp.encPtr(v.TituloEleitor)
		if err != nil {
			return nil, err
		}
		zonaSecaoEnc, err := imp.encPtr(v.ZonaSecao)
		if err != nil {
			return nil, err
		}
		enderecoEnc, err := imp.encPtr(v.Endereco)
		if err != nil {
			return nil, err
		}
		telefoneEnc, err := imp.encPtr(v.Telefone)
		if err != nil {
			return nil, err
		}
		contatoEmergenciaEnc, err := imp.encPtr(v.ContatoEmergencia)
		if err != nil {
			return nil, err
		}
		nomePaiEnc, err := imp.encPtr(v.NomePai)
		if err != nil {
			return nil, err
		}
		nomeMaeEnc, err := imp.encPtr(v.NomeMae)
		if err != nil {
			return nil, err
		}
		carteiraProfissionalEnc, err := imp.encPtr(v.CarteiraProfissional)
		if err != nil {
			return nil, err
		}
		vencimentoSalarioEnc, err := imp.encPtr(v.VencimentoOuSalario)
		if err != nil {
			return nil, err
		}

		status, statusPerdido := mapStatusFuncionario(v.Status)

		outras := ""
		if v.OutrasAnotacoes.Valid {
			outras = v.OutrasAnotacoes.String
		}
		if v.Horario.Valid && strings.TrimSpace(v.Horario.String) != "" {
			outras = strings.TrimSpace(outras + "\n[horario (V3): " + v.Horario.String + "]")
		}
		if statusPerdido != "" {
			outras = strings.TrimSpace(outras + "\n[status original (V3): " + statusPerdido + "]")
		}
		var outrasPtr *string
		if outras != "" {
			outrasPtr = &outras
		}

		var cadastradoPor *int64
		if v.CadastradoPor.Valid && usuarioIDs[v.CadastradoPor.Int64] {
			id := v.CadastradoPor.Int64
			cadastradoPor = &id
		} else if v.CadastradoPor.Valid {
			imp.avisar("funcionarios#%d: cadastrado_por=%d não existe entre os usuários importados — gravado como NULL", v.ID, v.CadastradoPor.Int64)
		}

		setorID, err := imp.resolverSetorID(tx, v.SecretariaLotacao)
		if err != nil {
			return nil, fmt.Errorf("funcionarios#%d: %w", v.ID, err)
		}

		alvo := funcionarioAlvo{
			ID:                      v.ID,
			Nome:                    v.Nome,
			Matricula:               nullStrPtr(v.Matricula),
			Vinculo:                 nullStrPtr(v.Vinculo),
			Cargo:                   nullStrPtr(v.Cargo),
			Funcao:                  nullStrPtr(v.Funcao),
			SetorID:                 setorID,
			Status:                  status,
			HorarioEntrada:          nullStrPtr(v.HorarioEntrada),
			HorarioSaida:            nullStrPtr(v.HorarioSaida),
			CargaHoraria:            nullStrPtr(v.CargaHoraria),
			DescansoSemanal:         nullStrPtr(v.DescansoSemanal),
			CPFEnc:                  cpfEnc,
			CPFHash:                 cpfHash,
			RGEnc:                   rgEnc,
			OrgaoEmissorEnc:         orgaoEmissorEnc,
			PISEnc:                  pisEnc,
			TituloEleitorEnc:        tituloEleitorEnc,
			ZonaSecaoEnc:            zonaSecaoEnc,
			EnderecoEnc:             enderecoEnc,
			TelefoneEnc:             telefoneEnc,
			ContatoEmergenciaEnc:    contatoEmergenciaEnc,
			NomePaiEnc:              nomePaiEnc,
			NomeMaeEnc:              nomeMaeEnc,
			CarteiraProfissionalEnc: carteiraProfissionalEnc,
			VencimentoSalarioEnc:    vencimentoSalarioEnc,
			DataNascimento:          nullTimePtr(v.DataNascimento),
			Sexo:                    nullStrPtr(v.Sexo),
			EstadoCivil:             nullStrPtr(v.EstadoCivil),
			Naturalidade:            nullStrPtr(v.Naturalidade),
			Nacionalidade:           nullStrPtr(v.Nacionalidade),
			Raca:                    nullStrPtr(v.Raca),
			TipoSanguineo:           nullStrPtr(v.TipoSanguineo),
			Estado:                  nullStrPtr(v.Estado),
			ServicoMilitar:          nullStrPtr(v.ServicoMilitar),
			Curso:                   nullStrPtr(v.Curso),
			PDC:                     v.PDC != 0,
			PDCTipo:                 nullStrPtr(v.PDCTipo),
			OutrasAnotacoes:         outrasPtr,
			DataAdmissao:            nullTimePtr(v.DataAdmissao),
			DataPosse:               nullTimePtr(v.DataPosse),
			DataPublicacao:          nullTimePtr(v.DataPublicacao),
			DataNomeacao:            nullTimePtr(v.DataNomeacao),
			DoeNomeacao:             nullStrPtr(v.DoeNomeacao),
			InicioAtividades:        nullTimePtr(v.InicioAtividades),
			DataDesligamento:        nullTimePtr(v.DataDesligamento),
			DoeDesligamento:         nullStrPtr(v.DoeDesligamento),
			FeriasInicio:            nullTimePtr(v.FeriasInicio),
			FeriasFinal:             nullTimePtr(v.FeriasFinal),
			CadastradoPor:           cadastradoPor,
		}
		if _, err := tx.NamedExec(query, alvo); err != nil {
			return nil, fmt.Errorf("inserindo funcionario#%d: %w", v.ID, err)
		}
		ids[v.ID] = true
	}
	return ids, nil
}

// ============================================================================
// estagiarios
// ============================================================================

type v3Estagiario struct {
	ID                   int64          `db:"id"`
	Nome                 sql.NullString `db:"nome"`
	Cargo                sql.NullString `db:"cargo"`
	SecretariaLotacao    sql.NullString `db:"secretaria_lotacao"`
	Curso                sql.NullString `db:"curso"`
	InicioContrato       sql.NullTime   `db:"inicio_contrato"`
	FinalContrato        sql.NullTime   `db:"final_contrato"`
	Horario              sql.NullString `db:"horario"`
	HorarioEntrada       sql.NullString `db:"horario_entrada"`
	HorarioSaida         sql.NullString `db:"horario_saida"`
	RecessoInicio        sql.NullTime   `db:"recesso_inicio"`
	RecessoFinal         sql.NullTime   `db:"recesso_final"`
	Status               sql.NullString `db:"status"`
	CadastradoPor        sql.NullInt64  `db:"cadastrado_por"`
	EtniaRaca            sql.NullString `db:"etnia_raca"`
	TipoSanguineo        sql.NullString `db:"tipo_sanguineo"`
	EstadoCivil          sql.NullString `db:"estado_civil"`
	PCD                  sql.NullString `db:"pcd"`
	TipoDeficiencia      sql.NullString `db:"tipo_deficiencia"`
	LaudoMedico          sql.NullString `db:"laudo_medico"`
	NomeEmergencia       sql.NullString `db:"nome_emergencia"`
	ParentescoEmergencia sql.NullString `db:"parentesco_emergencia"`
	ContatoEmergencia    sql.NullString `db:"contato_emergencia"`
	PeriodoAno           sql.NullString `db:"periodo_ano"`
	TurnoModalidade      sql.NullString `db:"turno_modalidade"`
	RA                   sql.NullString `db:"ra"`
	DataInicioCurso      sql.NullTime   `db:"data_inicio_curso"`
	DataFimCurso         sql.NullTime   `db:"data_fim_curso"`
	Banco                sql.NullString `db:"banco"`
	Agencia              sql.NullString `db:"agencia"`
	ContaCorrente        sql.NullString `db:"conta_corrente"`
	ValorBolsa           sql.NullString `db:"valor_bolsa"`
	AuxilioTransporte    sql.NullString `db:"auxilio_transporte"`
	DataInicioEstagio    sql.NullTime   `db:"data_inicio_estagio"`
	DataFimEstagio       sql.NullTime   `db:"data_fim_estagio"`
}

type estagiarioAlvo struct {
	ID                   int64      `db:"id"`
	Nome                 string     `db:"nome"`
	Cargo                *string    `db:"cargo"`
	SetorID              *int64     `db:"setor_id"`
	Curso                *string    `db:"curso"`
	RAEnc                *string    `db:"ra_enc"`
	PeriodoAno           *string    `db:"periodo_ano"`
	TurnoModalidade      *string    `db:"turno_modalidade"`
	DataInicioCurso      *time.Time `db:"data_inicio_curso"`
	DataFimCurso         *time.Time `db:"data_fim_curso"`
	InicioContrato       *time.Time `db:"inicio_contrato"`
	FinalContrato        *time.Time `db:"final_contrato"`
	DataInicioEstagio    *time.Time `db:"data_inicio_estagio"`
	DataFimEstagio       *time.Time `db:"data_fim_estagio"`
	Horario              *string    `db:"horario"`
	HorarioEntrada       *string    `db:"horario_entrada"`
	HorarioSaida         *string    `db:"horario_saida"`
	RecessoInicio        *time.Time `db:"recesso_inicio"`
	RecessoFinal         *time.Time `db:"recesso_final"`
	Status               string     `db:"status"`
	EtniaRaca            *string    `db:"etnia_raca"`
	TipoSanguineo        *string    `db:"tipo_sanguineo"`
	EstadoCivil          *string    `db:"estado_civil"`
	PCD                  bool       `db:"pcd"`
	TipoDeficiencia      *string    `db:"tipo_deficiencia"`
	LaudoMedico          bool       `db:"laudo_medico"`
	NomeEmergenciaEnc    *string    `db:"nome_emergencia_enc"`
	ParentescoEmergencia *string    `db:"parentesco_emergencia"`
	ContatoEmergenciaEnc *string    `db:"contato_emergencia_enc"`
	BancoEnc             *string    `db:"banco_enc"`
	AgenciaEnc           *string    `db:"agencia_enc"`
	ContaCorrenteEnc     *string    `db:"conta_corrente_enc"`
	ValorBolsaEnc        *string    `db:"valor_bolsa_enc"`
	AuxilioTransporteEnc *string    `db:"auxilio_transporte_enc"`
	CadastradoPor        *int64     `db:"cadastrado_por"`
}

func (imp *importer) importEstagiarios(tx *sqlx.Tx, usuarioIDs map[int64]bool) error {
	var rows []v3Estagiario
	err := imp.src.Select(&rows, `
		SELECT
			id, nome, cargo, secretaria_lotacao, curso,
			inicioContrato AS inicio_contrato, finalContrato AS final_contrato,
			horario, horario_entrada, horario_saida,
			recessoinicio AS recesso_inicio, recessofinal AS recesso_final,
			status, cadastrado_por, etnia_raca, tipo_sanguineo, estado_civil, pcd,
			tipo_deficiencia, laudo_medico, nome_emergencia, parentesco_emergencia,
			contato_emergencia, periodo_ano, turno_modalidade, ra, data_inicio_curso,
			data_fim_curso, banco, agencia, conta_corrente, valor_bolsa,
			auxilio_transporte, data_inicio_estagio, data_fim_estagio
		FROM estagiarios`)
	if err != nil {
		return fmt.Errorf("lendo origem: %w", err)
	}

	const query = `
		INSERT INTO estagiarios
			(id, nome, cargo, setor_id, curso, ra_enc, periodo_ano, turno_modalidade,
			 data_inicio_curso, data_fim_curso, inicio_contrato, final_contrato,
			 data_inicio_estagio, data_fim_estagio, horario, horario_entrada, horario_saida,
			 recesso_inicio, recesso_final, status, etnia_raca, tipo_sanguineo, estado_civil,
			 pcd, tipo_deficiencia, laudo_medico, nome_emergencia_enc, parentesco_emergencia,
			 contato_emergencia_enc, banco_enc, agencia_enc, conta_corrente_enc,
			 valor_bolsa_enc, auxilio_transporte_enc, cadastrado_por)
		VALUES
			(:id, :nome, :cargo, :setor_id, :curso, :ra_enc, :periodo_ano, :turno_modalidade,
			 :data_inicio_curso, :data_fim_curso, :inicio_contrato, :final_contrato,
			 :data_inicio_estagio, :data_fim_estagio, :horario, :horario_entrada, :horario_saida,
			 :recesso_inicio, :recesso_final, :status, :etnia_raca, :tipo_sanguineo, :estado_civil,
			 :pcd, :tipo_deficiencia, :laudo_medico, :nome_emergencia_enc, :parentesco_emergencia,
			 :contato_emergencia_enc, :banco_enc, :agencia_enc, :conta_corrente_enc,
			 :valor_bolsa_enc, :auxilio_transporte_enc, :cadastrado_por)`

	for _, v := range rows {
		raEnc, err := imp.encPtr(v.RA)
		if err != nil {
			return err
		}
		nomeEmergenciaEnc, err := imp.encPtr(v.NomeEmergencia)
		if err != nil {
			return err
		}
		contatoEmergenciaEnc, err := imp.encPtr(v.ContatoEmergencia)
		if err != nil {
			return err
		}
		bancoEnc, err := imp.encPtr(v.Banco)
		if err != nil {
			return err
		}
		agenciaEnc, err := imp.encPtr(v.Agencia)
		if err != nil {
			return err
		}
		contaCorrenteEnc, err := imp.encPtr(v.ContaCorrente)
		if err != nil {
			return err
		}
		valorBolsaEnc, err := imp.encPtr(v.ValorBolsa)
		if err != nil {
			return err
		}
		auxilioTransporteEnc, err := imp.encPtr(v.AuxilioTransporte)
		if err != nil {
			return err
		}

		nome := "SEM NOME (importado)"
		if v.Nome.Valid && strings.TrimSpace(v.Nome.String) != "" {
			nome = v.Nome.String
		} else {
			imp.avisar("estagiarios#%d: nome vazio na origem — gravado como placeholder", v.ID)
		}

		status := "ativo"
		if v.Status.Valid && strings.TrimSpace(v.Status.String) != "" {
			status = v.Status.String
		}

		var cadastradoPor *int64
		if v.CadastradoPor.Valid && usuarioIDs[v.CadastradoPor.Int64] {
			id := v.CadastradoPor.Int64
			cadastradoPor = &id
		} else if v.CadastradoPor.Valid {
			imp.avisar("estagiarios#%d: cadastrado_por=%d não existe entre os usuários importados — gravado como NULL", v.ID, v.CadastradoPor.Int64)
		}

		setorID, err := imp.resolverSetorID(tx, v.SecretariaLotacao)
		if err != nil {
			return fmt.Errorf("estagiarios#%d: %w", v.ID, err)
		}

		alvo := estagiarioAlvo{
			ID:                   v.ID,
			Nome:                 nome,
			Cargo:                nullStrPtr(v.Cargo),
			SetorID:              setorID,
			Curso:                nullStrPtr(v.Curso),
			RAEnc:                raEnc,
			PeriodoAno:           nullStrPtr(v.PeriodoAno),
			TurnoModalidade:      nullStrPtr(v.TurnoModalidade),
			DataInicioCurso:      nullTimePtr(v.DataInicioCurso),
			DataFimCurso:         nullTimePtr(v.DataFimCurso),
			InicioContrato:       nullTimePtr(v.InicioContrato),
			FinalContrato:        nullTimePtr(v.FinalContrato),
			DataInicioEstagio:    nullTimePtr(v.DataInicioEstagio),
			DataFimEstagio:       nullTimePtr(v.DataFimEstagio),
			Horario:              nullStrPtr(v.Horario),
			HorarioEntrada:       nullStrPtr(v.HorarioEntrada),
			HorarioSaida:         nullStrPtr(v.HorarioSaida),
			RecessoInicio:        nullTimePtr(v.RecessoInicio),
			RecessoFinal:         nullTimePtr(v.RecessoFinal),
			Status:               status,
			EtniaRaca:            nullStrPtr(v.EtniaRaca),
			TipoSanguineo:        nullStrPtr(v.TipoSanguineo),
			EstadoCivil:          nullStrPtr(v.EstadoCivil),
			PCD:                  simNaoParaBool(v.PCD),
			TipoDeficiencia:      nullStrPtr(v.TipoDeficiencia),
			LaudoMedico:          simNaoParaBool(v.LaudoMedico),
			NomeEmergenciaEnc:    nomeEmergenciaEnc,
			ParentescoEmergencia: nullStrPtr(v.ParentescoEmergencia),
			ContatoEmergenciaEnc: contatoEmergenciaEnc,
			BancoEnc:             bancoEnc,
			AgenciaEnc:           agenciaEnc,
			ContaCorrenteEnc:     contaCorrenteEnc,
			ValorBolsaEnc:        valorBolsaEnc,
			AuxilioTransporteEnc: auxilioTransporteEnc,
			CadastradoPor:        cadastradoPor,
		}
		if _, err := tx.NamedExec(query, alvo); err != nil {
			return fmt.Errorf("inserindo estagiario#%d: %w", v.ID, err)
		}
	}
	return nil
}

// ============================================================================
// beneficiarios / funcionario_ferias / funcionario_transferencias /
// feriados_municipais — cópias diretas, sem campos criptografados.
// ============================================================================

type v3Beneficiario struct {
	ID             int64          `db:"id"`
	Nome           string         `db:"nome"`
	Parentesco     sql.NullString `db:"parentesco"`
	DataNascimento sql.NullTime   `db:"data_nascimento"`
	FuncionarioID  int64          `db:"funcionario_id"`
}

func (imp *importer) importBeneficiarios(tx *sqlx.Tx, funcionarioIDs map[int64]bool) error {
	var rows []v3Beneficiario
	if err := imp.src.Select(&rows, `SELECT id, nome, parentesco, data_nascimento, funcionario_id FROM beneficiarios`); err != nil {
		return fmt.Errorf("lendo origem: %w", err)
	}
	const query = `
		INSERT INTO beneficiarios (id, funcionario_id, nome, parentesco, data_nascimento)
		VALUES (:id, :funcionario_id, :nome, :parentesco, :data_nascimento)`
	for _, v := range rows {
		if !funcionarioIDs[v.FuncionarioID] {
			imp.avisar("beneficiarios#%d: funcionario_id=%d não foi importado — linha ignorada", v.ID, v.FuncionarioID)
			continue
		}
		alvo := struct {
			ID             int64      `db:"id"`
			FuncionarioID  int64      `db:"funcionario_id"`
			Nome           string     `db:"nome"`
			Parentesco     *string    `db:"parentesco"`
			DataNascimento *time.Time `db:"data_nascimento"`
		}{v.ID, v.FuncionarioID, v.Nome, nullStrPtr(v.Parentesco), nullTimePtr(v.DataNascimento)}
		if _, err := tx.NamedExec(query, alvo); err != nil {
			return fmt.Errorf("inserindo beneficiario#%d: %w", v.ID, err)
		}
	}
	return nil
}

type v3FuncionarioFerias struct {
	ID                int64          `db:"id"`
	FuncionarioID     int64          `db:"funcionario_id"`
	PeriodoAquisicao  sql.NullString `db:"periodo_aquisicao"`
	PeriodoUtilizacao sql.NullString `db:"periodo_utilizacao"`
}

func (imp *importer) importFuncionarioFerias(tx *sqlx.Tx, funcionarioIDs map[int64]bool) error {
	var rows []v3FuncionarioFerias
	if err := imp.src.Select(&rows, `SELECT id, funcionario_id, periodo_aquisicao, periodo_utilizacao FROM funcionario_ferias`); err != nil {
		return fmt.Errorf("lendo origem: %w", err)
	}
	const query = `
		INSERT INTO funcionario_ferias (id, funcionario_id, periodo_aquisicao, periodo_utilizacao)
		VALUES (:id, :funcionario_id, :periodo_aquisicao, :periodo_utilizacao)`
	for _, v := range rows {
		if !funcionarioIDs[v.FuncionarioID] {
			imp.avisar("funcionario_ferias#%d: funcionario_id=%d não foi importado — linha ignorada", v.ID, v.FuncionarioID)
			continue
		}
		alvo := struct {
			ID                int64   `db:"id"`
			FuncionarioID     int64   `db:"funcionario_id"`
			PeriodoAquisicao  *string `db:"periodo_aquisicao"`
			PeriodoUtilizacao *string `db:"periodo_utilizacao"`
		}{v.ID, v.FuncionarioID, nullStrPtr(v.PeriodoAquisicao), nullStrPtr(v.PeriodoUtilizacao)}
		if _, err := tx.NamedExec(query, alvo); err != nil {
			return fmt.Errorf("inserindo funcionario_ferias#%d: %w", v.ID, err)
		}
	}
	return nil
}

type v3FuncionarioTransferencia struct {
	ID                int64          `db:"id"`
	FuncionarioID     int64          `db:"funcionario_id"`
	DataTransferencia sql.NullTime   `db:"data_transferencia"`
	DeLotacao         sql.NullString `db:"de_lotacao"`
	ParaLotacao       sql.NullString `db:"para_lotacao"`
}

func (imp *importer) importFuncionarioTransferencias(tx *sqlx.Tx, funcionarioIDs map[int64]bool) error {
	var rows []v3FuncionarioTransferencia
	if err := imp.src.Select(&rows, `SELECT id, funcionario_id, data_transferencia, de_lotacao, para_lotacao FROM funcionario_transferencias`); err != nil {
		return fmt.Errorf("lendo origem: %w", err)
	}
	const query = `
		INSERT INTO funcionario_transferencias (id, funcionario_id, data_transferencia, de_lotacao, para_lotacao)
		VALUES (:id, :funcionario_id, :data_transferencia, :de_lotacao, :para_lotacao)`
	for _, v := range rows {
		if !funcionarioIDs[v.FuncionarioID] {
			imp.avisar("funcionario_transferencias#%d: funcionario_id=%d não foi importado — linha ignorada", v.ID, v.FuncionarioID)
			continue
		}
		alvo := struct {
			ID                int64      `db:"id"`
			FuncionarioID     int64      `db:"funcionario_id"`
			DataTransferencia *time.Time `db:"data_transferencia"`
			DeLotacao         *string    `db:"de_lotacao"`
			ParaLotacao       *string    `db:"para_lotacao"`
		}{v.ID, v.FuncionarioID, nullTimePtr(v.DataTransferencia), nullStrPtr(v.DeLotacao), nullStrPtr(v.ParaLotacao)}
		if _, err := tx.NamedExec(query, alvo); err != nil {
			return fmt.Errorf("inserindo funcionario_transferencias#%d: %w", v.ID, err)
		}
	}
	return nil
}

type v3FeriadoMunicipal struct {
	ID               int64     `db:"id"`
	Estado           string    `db:"estado"`
	Data             time.Time `db:"data"`
	Descricao        string    `db:"descricao"`
	PontoFacultativo int64     `db:"ponto_facultativo"`
}

func (imp *importer) importFeriadosMunicipais(tx *sqlx.Tx) error {
	var rows []v3FeriadoMunicipal
	err := imp.src.Select(&rows, `
		SELECT id, estado, data, descricao, COALESCE(ponto_facultativo,0) AS ponto_facultativo
		FROM feriados_municipais`)
	if err != nil {
		return fmt.Errorf("lendo origem: %w", err)
	}
	// INSERT IGNORE porque (estado, data) é UNIQUE no destino e a origem
	// pode ter entrado em conflito com algo já semeado manualmente.
	const query = `
		INSERT IGNORE INTO feriados_municipais (id, estado, data, descricao, ponto_facultativo)
		VALUES (:id, :estado, :data, :descricao, :ponto_facultativo)`
	for _, v := range rows {
		alvo := struct {
			ID               int64     `db:"id"`
			Estado           string    `db:"estado"`
			Data             time.Time `db:"data"`
			Descricao        string    `db:"descricao"`
			PontoFacultativo bool      `db:"ponto_facultativo"`
		}{v.ID, v.Estado, v.Data, v.Descricao, v.PontoFacultativo != 0}
		if _, err := tx.NamedExec(query, alvo); err != nil {
			return fmt.Errorf("inserindo feriado_municipal#%d: %w", v.ID, err)
		}
	}
	return nil
}

// pickNonEmpty devolve a primeira das duas colunas de origem que tiver
// valor não vazio — usado para reconciliar `rg`/`identidade` (V3 tinha as
// duas colunas para o mesmo dado, o V4 mantém só `rg_enc`).
func pickNonEmpty(a, b sql.NullString) sql.NullString {
	if a.Valid && strings.TrimSpace(a.String) != "" {
		return a
	}
	return b
}
