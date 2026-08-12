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

// FuncionarioRepository concentra a criptografia/decriptografia de todos os
// campos sensíveis de `funcionarios`. Handlers e services só enxergam
// models.Funcionario (texto claro em memória); o que toca o banco é sempre
// FuncionarioRow (ciphertext).
type FuncionarioRepository struct {
	db            *sqlx.DB
	enc           *crypto.Encryptor
	blindIndexKey []byte
}

func NewFuncionarioRepository(db *sqlx.DB, enc *crypto.Encryptor, blindIndexKey []byte) *FuncionarioRepository {
	return &FuncionarioRepository{db: db, enc: enc, blindIndexKey: blindIndexKey}
}

const funcionarioColumns = `
	id, nome, matricula, vinculo, cargo, funcao, secretaria_lotacao, status,
	cpf_enc, cpf_hash, rg_enc, orgao_emissor_enc, pis_enc, titulo_eleitor_enc,
	endereco_enc, telefone_enc, contato_emergencia_enc, nome_pai_enc, nome_mae_enc,
	vencimento_salario_enc, data_nascimento, sexo, estado_civil,
	data_admissao, cadastrado_por, created_at, updated_at, deleted_at
`

func (r *FuncionarioRepository) FindByID(ctx context.Context, id int64) (*models.Funcionario, error) {
	var row models.FuncionarioRow
	err := r.db.GetContext(ctx, &row, `SELECT `+funcionarioColumns+` FROM funcionarios WHERE id = ? AND deleted_at IS NULL`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar funcionario por id: %w", err)
	}
	return r.decrypt(row)
}

// FindByCPF localiza um funcionário pelo CPF sem nunca decriptografar a
// coluna em massa: calcula o blind index do CPF informado e busca por
// igualdade nele.
func (r *FuncionarioRepository) FindByCPF(ctx context.Context, cpf string) (*models.Funcionario, error) {
	hash := crypto.BlindIndex(r.blindIndexKey, cpf)
	var row models.FuncionarioRow
	err := r.db.GetContext(ctx, &row, `SELECT `+funcionarioColumns+` FROM funcionarios WHERE cpf_hash = ? AND deleted_at IS NULL`, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository: buscar funcionario por cpf: %w", err)
	}
	return r.decrypt(row)
}

// List retorna uma página de funcionários ativos. Sem filtro por CPF aqui
// de propósito: listagens não devem decriptografar em lote só para exibir
// uma tabela — a UI mostra CPF mascarado/no detalhe do registro.
func (r *FuncionarioRepository) List(ctx context.Context, limit, offset int) ([]*models.Funcionario, error) {
	var rows []models.FuncionarioRow
	err := r.db.SelectContext(ctx, &rows, `
		SELECT `+funcionarioColumns+`
		FROM funcionarios
		WHERE deleted_at IS NULL
		ORDER BY nome
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: listar funcionarios: %w", err)
	}

	out := make([]*models.Funcionario, 0, len(rows))
	for _, row := range rows {
		f, err := r.decrypt(row)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

func (r *FuncionarioRepository) Create(ctx context.Context, f *models.Funcionario) (int64, error) {
	enc, hash, err := r.encryptFields(f)
	if err != nil {
		return 0, err
	}

	res, err := r.db.ExecContext(ctx, `
		INSERT INTO funcionarios (
			nome, matricula, vinculo, cargo, funcao, secretaria_lotacao, status,
			cpf_enc, cpf_hash, rg_enc, orgao_emissor_enc, pis_enc, titulo_eleitor_enc,
			endereco_enc, telefone_enc, contato_emergencia_enc, nome_pai_enc, nome_mae_enc,
			vencimento_salario_enc, data_nascimento, sexo, estado_civil,
			data_admissao, cadastrado_por
		) VALUES (
			?, ?, ?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?,
			?, ?, ?, ?, ?,
			?, ?, ?, ?,
			?, ?
		)
	`,
		f.Nome, f.Matricula, f.Vinculo, f.Cargo, f.Funcao, f.SecretariaLotacao, f.Status,
		nullableStr(enc.cpf), nullableStr(hash.cpf), nullableStr(enc.rg), nullableStr(enc.orgaoEmissor), nullableStr(enc.pis), nullableStr(enc.tituloEleitor),
		nullableStr(enc.endereco), nullableStr(enc.telefone), nullableStr(enc.contatoEmergencia), nullableStr(enc.nomePai), nullableStr(enc.nomeMae),
		nullableStr(enc.vencimentoSalario), f.DataNascimento, f.Sexo, f.EstadoCivil,
		f.DataAdmissao, f.CadastradoPor,
	)
	if err != nil {
		return 0, fmt.Errorf("repository: inserir funcionario: %w", err)
	}
	return res.LastInsertId()
}

type encryptedFields struct {
	cpf, rg, orgaoEmissor, pis, tituloEleitor  string
	endereco, telefone, contatoEmergencia      string
	nomePai, nomeMae, vencimentoSalario        string
}

type hashFields struct {
	cpf string
}

func (r *FuncionarioRepository) encryptFields(f *models.Funcionario) (encryptedFields, hashFields, error) {
	var enc encryptedFields
	var err error

	plain := []struct {
		src *string
		dst *string
	}{
		{&f.CPF, &enc.cpf},
		{&f.RG, &enc.rg},
		{&f.OrgaoEmissor, &enc.orgaoEmissor},
		{&f.PIS, &enc.pis},
		{&f.TituloEleitor, &enc.tituloEleitor},
		{&f.Endereco, &enc.endereco},
		{&f.Telefone, &enc.telefone},
		{&f.ContatoEmergencia, &enc.contatoEmergencia},
		{&f.NomePai, &enc.nomePai},
		{&f.NomeMae, &enc.nomeMae},
		{&f.VencimentoSalario, &enc.vencimentoSalario},
	}
	for _, p := range plain {
		*p.dst, err = r.enc.Encrypt(*p.src)
		if err != nil {
			return enc, hashFields{}, fmt.Errorf("repository: criptografar campo sensível de funcionario: %w", err)
		}
	}

	return enc, hashFields{cpf: crypto.BlindIndex(r.blindIndexKey, f.CPF)}, nil
}

func (r *FuncionarioRepository) decrypt(row models.FuncionarioRow) (*models.Funcionario, error) {
	dec := func(s *string) (string, error) { return r.enc.Decrypt(deref(s)) }

	cpf, err := dec(row.CPFEnc)
	if err != nil {
		return nil, fmt.Errorf("repository: decriptografar cpf do funcionario %d: %w", row.ID, err)
	}
	rg, err := dec(row.RGEnc)
	if err != nil {
		return nil, fmt.Errorf("repository: decriptografar rg do funcionario %d: %w", row.ID, err)
	}
	orgaoEmissor, err := dec(row.OrgaoEmissorEnc)
	if err != nil {
		return nil, err
	}
	pis, err := dec(row.PISEnc)
	if err != nil {
		return nil, err
	}
	tituloEleitor, err := dec(row.TituloEleitorEnc)
	if err != nil {
		return nil, err
	}
	endereco, err := dec(row.EnderecoEnc)
	if err != nil {
		return nil, err
	}
	telefone, err := dec(row.TelefoneEnc)
	if err != nil {
		return nil, err
	}
	contatoEmergencia, err := dec(row.ContatoEmergenciaEnc)
	if err != nil {
		return nil, err
	}
	nomePai, err := dec(row.NomePaiEnc)
	if err != nil {
		return nil, err
	}
	nomeMae, err := dec(row.NomeMaeEnc)
	if err != nil {
		return nil, err
	}
	vencimentoSalario, err := dec(row.VencimentoSalarioEnc)
	if err != nil {
		return nil, err
	}

	return &models.Funcionario{
		ID:                row.ID,
		Nome:              row.Nome,
		Matricula:         row.Matricula,
		Vinculo:           row.Vinculo,
		Cargo:             row.Cargo,
		Funcao:            row.Funcao,
		SecretariaLotacao: row.SecretariaLotacao,
		Status:            row.Status,
		CPF:               cpf,
		RG:                rg,
		OrgaoEmissor:      orgaoEmissor,
		PIS:               pis,
		TituloEleitor:     tituloEleitor,
		Endereco:          endereco,
		Telefone:          telefone,
		ContatoEmergencia: contatoEmergencia,
		NomePai:           nomePai,
		NomeMae:           nomeMae,
		VencimentoSalario: vencimentoSalario,
		DataNascimento:    row.DataNascimento,
		Sexo:              row.Sexo,
		EstadoCivil:       row.EstadoCivil,
		DataAdmissao:      row.DataAdmissao,
		CadastradoPor:     row.CadastradoPor,
		CreatedAt:         row.CreatedAt,
		UpdatedAt:         row.UpdatedAt,
	}, nil
}
