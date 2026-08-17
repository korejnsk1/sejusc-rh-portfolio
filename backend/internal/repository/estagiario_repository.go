package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"sejuscrh-v4/backend/internal/crypto"
	"sejuscrh-v4/backend/internal/models"
)

// EstagiarioRepository segue exatamente o mesmo padrão de
// FuncionarioRepository: todo campo sensível (CPF, RA, contato de
// emergência, dados bancários, valor da bolsa) é criptografado antes do
// INSERT/UPDATE e só decriptografado depois do SELECT, aqui dentro.
type EstagiarioRepository struct {
	db            *sqlx.DB
	enc           *crypto.Encryptor
	blindIndexKey []byte
}

func NewEstagiarioRepository(db *sqlx.DB, enc *crypto.Encryptor, blindIndexKey []byte) *EstagiarioRepository {
	return &EstagiarioRepository{db: db, enc: enc, blindIndexKey: blindIndexKey}
}

// estagiarioColumns qualifica tudo com "estagiarios." pelo mesmo motivo
// de funcionarioColumns: setor_nome vem de um LEFT JOIN em setores, que
// também tem uma coluna "nome".
const estagiarioColumns = `
	estagiarios.id, estagiarios.nome, estagiarios.cargo, estagiarios.setor_id, setores.nome AS setor_nome,
	estagiarios.curso, estagiarios.periodo_ano, estagiarios.turno_modalidade, estagiarios.status,
	estagiarios.ra_enc, estagiarios.cpf_enc, estagiarios.cpf_hash, estagiarios.nome_emergencia_enc,
	estagiarios.parentesco_emergencia, estagiarios.contato_emergencia_enc,
	estagiarios.banco_enc, estagiarios.agencia_enc, estagiarios.conta_corrente_enc,
	estagiarios.valor_bolsa_enc, estagiarios.auxilio_transporte_enc,
	estagiarios.etnia_raca, estagiarios.tipo_sanguineo, estagiarios.estado_civil,
	estagiarios.pcd, estagiarios.tipo_deficiencia, estagiarios.laudo_medico,
	estagiarios.data_inicio_curso, estagiarios.data_fim_curso, estagiarios.inicio_contrato, estagiarios.final_contrato,
	estagiarios.data_inicio_estagio, estagiarios.data_fim_estagio,
	estagiarios.horario, estagiarios.horario_entrada, estagiarios.horario_saida,
	estagiarios.recesso_inicio, estagiarios.recesso_final,
	estagiarios.cadastrado_por, estagiarios.created_at, estagiarios.updated_at, estagiarios.deleted_at
`

const estagiarioFrom = `FROM estagiarios LEFT JOIN setores ON setores.id = estagiarios.setor_id`

func (r *EstagiarioRepository) FindByID(ctx context.Context, id int64) (*models.Estagiario, error) {
	var row models.EstagiarioRow
	err := r.db.GetContext(ctx, &row, `SELECT `+estagiarioColumns+` `+estagiarioFrom+` WHERE estagiarios.id = ? AND estagiarios.deleted_at IS NULL`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar estagiario por id: %w", err)
	}
	return r.decrypt(row)
}

// EstagiarioFilter reúne os filtros opcionais de List — mesmo espírito de
// FuncionarioFilter.
type EstagiarioFilter struct {
	Nome              string
	Curso             string
	SetorID           *int64
	Status            string
	IncluirDesligados bool
	Limit             int
	Offset            int
}

func (r *EstagiarioRepository) List(ctx context.Context, f EstagiarioFilter) ([]*models.Estagiario, int64, error) {
	where := "WHERE 1=1"
	args := []any{}

	if !f.IncluirDesligados {
		where += " AND estagiarios.deleted_at IS NULL"
	}
	if f.Nome != "" {
		where += " AND estagiarios.nome LIKE ?"
		args = append(args, "%"+f.Nome+"%")
	}
	if f.Curso != "" {
		where += " AND estagiarios.curso = ?"
		args = append(args, f.Curso)
	}
	if f.SetorID != nil {
		where += " AND estagiarios.setor_id = ?"
		args = append(args, *f.SetorID)
	}
	if f.Status != "" {
		where += " AND estagiarios.status = ?"
		args = append(args, f.Status)
	}

	var total int64
	if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM estagiarios "+where, args...); err != nil {
		return nil, 0, fmt.Errorf("repository: contar estagiarios: %w", err)
	}

	var rows []models.EstagiarioRow
	query := "SELECT " + estagiarioColumns + " " + estagiarioFrom + " " + where + " ORDER BY estagiarios.nome LIMIT ? OFFSET ?"
	if err := r.db.SelectContext(ctx, &rows, query, append(args, f.Limit, f.Offset)...); err != nil {
		return nil, 0, fmt.Errorf("repository: listar estagiarios: %w", err)
	}

	out := make([]*models.Estagiario, 0, len(rows))
	for _, row := range rows {
		item, err := r.decrypt(row)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	return out, total, nil
}

func (r *EstagiarioRepository) Create(ctx context.Context, e *models.Estagiario) (int64, error) {
	enc, hash, err := r.encryptFields(e)
	if err != nil {
		return 0, err
	}

	res, err := r.db.ExecContext(ctx, `
		INSERT INTO estagiarios (
			nome, cargo, setor_id, curso, periodo_ano, turno_modalidade, status,
			ra_enc, cpf_enc, cpf_hash, nome_emergencia_enc, parentesco_emergencia, contato_emergencia_enc,
			banco_enc, agencia_enc, conta_corrente_enc, valor_bolsa_enc, auxilio_transporte_enc,
			etnia_raca, tipo_sanguineo, estado_civil, pcd, tipo_deficiencia, laudo_medico,
			data_inicio_curso, data_fim_curso, inicio_contrato, final_contrato,
			data_inicio_estagio, data_fim_estagio,
			horario, horario_entrada, horario_saida, recesso_inicio, recesso_final,
			cadastrado_por
		) VALUES (
			?, ?, ?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?,
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?,
			?, ?, ?, ?, ?,
			?
		)
	`,
		e.Nome, e.Cargo, e.SetorID, e.Curso, e.PeriodoAno, e.TurnoModalidade, e.Status,
		nullableStr(enc.ra), nullableStr(enc.cpf), nullableStr(hash.cpf), nullableStr(enc.nomeEmergencia), e.ParentescoEmergencia, nullableStr(enc.contatoEmergencia),
		nullableStr(enc.banco), nullableStr(enc.agencia), nullableStr(enc.contaCorrente), nullableStr(enc.valorBolsa), nullableStr(enc.auxilioTransporte),
		e.EtniaRaca, e.TipoSanguineo, e.EstadoCivil, e.PCD, e.TipoDeficiencia, e.LaudoMedico,
		e.DataInicioCurso, e.DataFimCurso, e.InicioContrato, e.FinalContrato,
		e.DataInicioEstagio, e.DataFimEstagio,
		e.Horario, e.HorarioEntrada, e.HorarioSaida, e.RecessoInicio, e.RecessoFinal,
		e.CadastradoPor,
	)
	if err != nil {
		if errors.Is(mysqlDuplicateKey(err), ErrDuplicate) {
			return 0, ErrDuplicate
		}
		return 0, fmt.Errorf("repository: inserir estagiario: %w", err)
	}
	return res.LastInsertId()
}

func (r *EstagiarioRepository) Update(ctx context.Context, id int64, e *models.Estagiario) error {
	enc, hash, err := r.encryptFields(e)
	if err != nil {
		return err
	}

	res, err := r.db.ExecContext(ctx, `
		UPDATE estagiarios SET
			nome = ?, cargo = ?, setor_id = ?, curso = ?, periodo_ano = ?, turno_modalidade = ?, status = ?,
			ra_enc = ?, cpf_enc = ?, cpf_hash = ?, nome_emergencia_enc = ?, parentesco_emergencia = ?, contato_emergencia_enc = ?,
			banco_enc = ?, agencia_enc = ?, conta_corrente_enc = ?, valor_bolsa_enc = ?, auxilio_transporte_enc = ?,
			etnia_raca = ?, tipo_sanguineo = ?, estado_civil = ?, pcd = ?, tipo_deficiencia = ?, laudo_medico = ?,
			data_inicio_curso = ?, data_fim_curso = ?, inicio_contrato = ?, final_contrato = ?,
			data_inicio_estagio = ?, data_fim_estagio = ?,
			horario = ?, horario_entrada = ?, horario_saida = ?, recesso_inicio = ?, recesso_final = ?
		WHERE id = ? AND deleted_at IS NULL
	`,
		e.Nome, e.Cargo, e.SetorID, e.Curso, e.PeriodoAno, e.TurnoModalidade, e.Status,
		nullableStr(enc.ra), nullableStr(enc.cpf), nullableStr(hash.cpf), nullableStr(enc.nomeEmergencia), e.ParentescoEmergencia, nullableStr(enc.contatoEmergencia),
		nullableStr(enc.banco), nullableStr(enc.agencia), nullableStr(enc.contaCorrente), nullableStr(enc.valorBolsa), nullableStr(enc.auxilioTransporte),
		e.EtniaRaca, e.TipoSanguineo, e.EstadoCivil, e.PCD, e.TipoDeficiencia, e.LaudoMedico,
		e.DataInicioCurso, e.DataFimCurso, e.InicioContrato, e.FinalContrato,
		e.DataInicioEstagio, e.DataFimEstagio,
		e.Horario, e.HorarioEntrada, e.HorarioSaida, e.RecessoInicio, e.RecessoFinal, id,
	)
	if err != nil {
		if errors.Is(mysqlDuplicateKey(err), ErrDuplicate) {
			return ErrDuplicate
		}
		return fmt.Errorf("repository: atualizar estagiario: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *EstagiarioRepository) SoftDelete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE estagiarios SET deleted_at = NOW(), status = 'desligado' WHERE id = ? AND deleted_at IS NULL
	`, id)
	if err != nil {
		return fmt.Errorf("repository: desligar estagiario: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *EstagiarioRepository) Restore(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE estagiarios SET deleted_at = NULL, status = 'ativo' WHERE id = ? AND deleted_at IS NOT NULL
	`, id)
	if err != nil {
		return fmt.Errorf("repository: restaurar estagiario: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

type estagiarioEncryptedFields struct {
	ra, cpf, nomeEmergencia, contatoEmergencia                   string
	banco, agencia, contaCorrente, valorBolsa, auxilioTransporte string
}

func (r *EstagiarioRepository) encryptFields(e *models.Estagiario) (estagiarioEncryptedFields, hashFields, error) {
	var enc estagiarioEncryptedFields
	var err error

	plain := []struct {
		src *string
		dst *string
	}{
		{&e.RA, &enc.ra},
		{&e.CPF, &enc.cpf},
		{&e.NomeEmergencia, &enc.nomeEmergencia},
		{&e.ContatoEmergencia, &enc.contatoEmergencia},
		{&e.Banco, &enc.banco},
		{&e.Agencia, &enc.agencia},
		{&e.ContaCorrente, &enc.contaCorrente},
		{&e.ValorBolsa, &enc.valorBolsa},
		{&e.AuxilioTransporte, &enc.auxilioTransporte},
	}
	for _, p := range plain {
		*p.dst, err = r.enc.Encrypt(*p.src)
		if err != nil {
			return enc, hashFields{}, fmt.Errorf("repository: criptografar campo sensível de estagiario: %w", err)
		}
	}

	return enc, hashFields{cpf: crypto.BlindIndex(r.blindIndexKey, e.CPF)}, nil
}

func (r *EstagiarioRepository) decrypt(row models.EstagiarioRow) (*models.Estagiario, error) {
	dec := func(s *string) (string, error) { return r.enc.Decrypt(deref(s)) }

	ra, err := dec(row.RAEnc)
	if err != nil {
		return nil, fmt.Errorf("repository: decriptografar ra do estagiario %d: %w", row.ID, err)
	}
	cpf, err := dec(row.CPFEnc)
	if err != nil {
		return nil, fmt.Errorf("repository: decriptografar cpf do estagiario %d: %w", row.ID, err)
	}
	nomeEmergencia, err := dec(row.NomeEmergenciaEnc)
	if err != nil {
		return nil, err
	}
	contatoEmergencia, err := dec(row.ContatoEmergenciaEnc)
	if err != nil {
		return nil, err
	}
	banco, err := dec(row.BancoEnc)
	if err != nil {
		return nil, err
	}
	agencia, err := dec(row.AgenciaEnc)
	if err != nil {
		return nil, err
	}
	contaCorrente, err := dec(row.ContaCorrenteEnc)
	if err != nil {
		return nil, err
	}
	valorBolsa, err := dec(row.ValorBolsaEnc)
	if err != nil {
		return nil, err
	}
	auxilioTransporte, err := dec(row.AuxilioTransporteEnc)
	if err != nil {
		return nil, err
	}

	return &models.Estagiario{
		ID:                   row.ID,
		Nome:                 row.Nome,
		Cargo:                row.Cargo,
		SetorID:              row.SetorID,
		SecretariaLotacao:    row.SetorNome,
		Curso:                row.Curso,
		PeriodoAno:           row.PeriodoAno,
		TurnoModalidade:      row.TurnoModalidade,
		Status:               row.Status,
		RA:                   ra,
		CPF:                  cpf,
		NomeEmergencia:       nomeEmergencia,
		ParentescoEmergencia: row.ParentescoEmergencia,
		ContatoEmergencia:    contatoEmergencia,
		Banco:                banco,
		Agencia:              agencia,
		ContaCorrente:        contaCorrente,
		ValorBolsa:           valorBolsa,
		AuxilioTransporte:    auxilioTransporte,
		EtniaRaca:            row.EtniaRaca,
		TipoSanguineo:        row.TipoSanguineo,
		EstadoCivil:          row.EstadoCivil,
		PCD:                  row.PCD,
		TipoDeficiencia:      row.TipoDeficiencia,
		LaudoMedico:          row.LaudoMedico,
		DataInicioCurso:      row.DataInicioCurso,
		DataFimCurso:         row.DataFimCurso,
		InicioContrato:       row.InicioContrato,
		FinalContrato:        row.FinalContrato,
		DataInicioEstagio:    row.DataInicioEstagio,
		DataFimEstagio:       row.DataFimEstagio,
		Horario:              row.Horario,
		HorarioEntrada:       row.HorarioEntrada,
		HorarioSaida:         row.HorarioSaida,
		RecessoInicio:        row.RecessoInicio,
		RecessoFinal:         row.RecessoFinal,
		CadastradoPor:        row.CadastradoPor,
		CreatedAt:            row.CreatedAt,
		UpdatedAt:            row.UpdatedAt,
	}, nil
}
