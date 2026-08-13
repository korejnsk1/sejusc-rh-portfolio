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

const estagiarioColumns = `
	id, nome, cargo, secretaria_lotacao, curso, periodo_ano, turno_modalidade, status,
	ra_enc, cpf_enc, cpf_hash, nome_emergencia_enc, parentesco_emergencia, contato_emergencia_enc,
	banco_enc, agencia_enc, conta_corrente_enc, valor_bolsa_enc, auxilio_transporte_enc,
	etnia_raca, tipo_sanguineo, estado_civil, pcd, tipo_deficiencia, laudo_medico,
	data_inicio_curso, data_fim_curso, inicio_contrato, final_contrato,
	data_inicio_estagio, data_fim_estagio, cadastrado_por, created_at, updated_at, deleted_at
`

func (r *EstagiarioRepository) FindByID(ctx context.Context, id int64) (*models.Estagiario, error) {
	var row models.EstagiarioRow
	err := r.db.GetContext(ctx, &row, `SELECT `+estagiarioColumns+` FROM estagiarios WHERE id = ? AND deleted_at IS NULL`, id)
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
	SecretariaLotacao string
	Status            string
	IncluirDesligados bool
	Limit             int
	Offset            int
}

func (r *EstagiarioRepository) List(ctx context.Context, f EstagiarioFilter) ([]*models.Estagiario, int64, error) {
	where := "WHERE 1=1"
	args := []any{}

	if !f.IncluirDesligados {
		where += " AND deleted_at IS NULL"
	}
	if f.Nome != "" {
		where += " AND nome LIKE ?"
		args = append(args, "%"+f.Nome+"%")
	}
	if f.Curso != "" {
		where += " AND curso = ?"
		args = append(args, f.Curso)
	}
	if f.SecretariaLotacao != "" {
		where += " AND secretaria_lotacao = ?"
		args = append(args, f.SecretariaLotacao)
	}
	if f.Status != "" {
		where += " AND status = ?"
		args = append(args, f.Status)
	}

	var total int64
	if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM estagiarios "+where, args...); err != nil {
		return nil, 0, fmt.Errorf("repository: contar estagiarios: %w", err)
	}

	var rows []models.EstagiarioRow
	query := "SELECT " + estagiarioColumns + " FROM estagiarios " + where + " ORDER BY nome LIMIT ? OFFSET ?"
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
			nome, cargo, secretaria_lotacao, curso, periodo_ano, turno_modalidade, status,
			ra_enc, cpf_enc, cpf_hash, nome_emergencia_enc, parentesco_emergencia, contato_emergencia_enc,
			banco_enc, agencia_enc, conta_corrente_enc, valor_bolsa_enc, auxilio_transporte_enc,
			etnia_raca, tipo_sanguineo, estado_civil, pcd, tipo_deficiencia, laudo_medico,
			data_inicio_curso, data_fim_curso, inicio_contrato, final_contrato,
			data_inicio_estagio, data_fim_estagio, cadastrado_por
		) VALUES (
			?, ?, ?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?,
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?, ?
		)
	`,
		e.Nome, e.Cargo, e.SecretariaLotacao, e.Curso, e.PeriodoAno, e.TurnoModalidade, e.Status,
		nullableStr(enc.ra), nullableStr(enc.cpf), nullableStr(hash.cpf), nullableStr(enc.nomeEmergencia), e.ParentescoEmergencia, nullableStr(enc.contatoEmergencia),
		nullableStr(enc.banco), nullableStr(enc.agencia), nullableStr(enc.contaCorrente), nullableStr(enc.valorBolsa), nullableStr(enc.auxilioTransporte),
		e.EtniaRaca, e.TipoSanguineo, e.EstadoCivil, e.PCD, e.TipoDeficiencia, e.LaudoMedico,
		e.DataInicioCurso, e.DataFimCurso, e.InicioContrato, e.FinalContrato,
		e.DataInicioEstagio, e.DataFimEstagio, e.CadastradoPor,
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
			nome = ?, cargo = ?, secretaria_lotacao = ?, curso = ?, periodo_ano = ?, turno_modalidade = ?, status = ?,
			ra_enc = ?, cpf_enc = ?, cpf_hash = ?, nome_emergencia_enc = ?, parentesco_emergencia = ?, contato_emergencia_enc = ?,
			banco_enc = ?, agencia_enc = ?, conta_corrente_enc = ?, valor_bolsa_enc = ?, auxilio_transporte_enc = ?,
			etnia_raca = ?, tipo_sanguineo = ?, estado_civil = ?, pcd = ?, tipo_deficiencia = ?, laudo_medico = ?,
			data_inicio_curso = ?, data_fim_curso = ?, inicio_contrato = ?, final_contrato = ?,
			data_inicio_estagio = ?, data_fim_estagio = ?
		WHERE id = ? AND deleted_at IS NULL
	`,
		e.Nome, e.Cargo, e.SecretariaLotacao, e.Curso, e.PeriodoAno, e.TurnoModalidade, e.Status,
		nullableStr(enc.ra), nullableStr(enc.cpf), nullableStr(hash.cpf), nullableStr(enc.nomeEmergencia), e.ParentescoEmergencia, nullableStr(enc.contatoEmergencia),
		nullableStr(enc.banco), nullableStr(enc.agencia), nullableStr(enc.contaCorrente), nullableStr(enc.valorBolsa), nullableStr(enc.auxilioTransporte),
		e.EtniaRaca, e.TipoSanguineo, e.EstadoCivil, e.PCD, e.TipoDeficiencia, e.LaudoMedico,
		e.DataInicioCurso, e.DataFimCurso, e.InicioContrato, e.FinalContrato,
		e.DataInicioEstagio, e.DataFimEstagio, id,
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
		SecretariaLotacao:    row.SecretariaLotacao,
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
		CadastradoPor:        row.CadastradoPor,
		CreatedAt:            row.CreatedAt,
		UpdatedAt:            row.UpdatedAt,
	}, nil
}
