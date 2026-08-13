package repository

import (
	"context"
	"testing"
)

// TestListas_NuncaDevolvemSliceNil trava a correção de um bug real
// (achado pelo TestDocumentoHTTP_UploadListarBaixarArquivarExcluir, em
// internal/server, que quebrou com panic de "null" onde esperava uma
// lista): vários métodos List* deste pacote declaravam `var out []T` e
// devolviam sem inicializar quando zero linhas batiam — um slice Go nil
// serializa como `null` no JSON (não `[]`), o que quebraria qualquer
// código de frontend que chame `.map()`/`.length` sem checar null antes.
//
// Este teste não cobre CRUD completo de cada repositório (isso ficaria
// grande demais pra um teste só) — só a garantia pontual de que "zero
// resultados" nunca vira nil nestes métodos específicos, todos já
// corrigidos.
func TestListas_NuncaDevolvemSliceNil(t *testing.T) {
	db, enc, blindKey := setupTestDB(t)
	ctx := context.Background()

	funcRepo := NewFuncionarioRepository(db, enc, blindKey)
	funcionarioID := criarFuncionarioFixture(t, funcRepo, "Sem Nada Vinculado")

	t.Run("FeriadoRepository.List", func(t *testing.T) {
		out, err := NewFeriadoRepository(db).List(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Error("List() devolveu nil, want slice vazio não-nil")
		}
	})

	t.Run("FeriadoRepository.ListByAno", func(t *testing.T) {
		out, err := NewFeriadoRepository(db).ListByAno(ctx, 1999) // ano sem nenhum feriado cadastrado
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Error("ListByAno() devolveu nil, want slice vazio não-nil")
		}
	})

	t.Run("AuditLogRepository.List", func(t *testing.T) {
		out, _, err := NewAuditLogRepository(db).List(ctx, AuditLogFilter{Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Error("List() devolveu nil, want slice vazio não-nil")
		}
	})

	t.Run("ArquivoZipRepository.List", func(t *testing.T) {
		out, _, err := NewArquivoZipRepository(db).List(ctx, ArquivoZipFilter{Limit: 10})
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Error("List() devolveu nil, want slice vazio não-nil")
		}
	})

	t.Run("BeneficiarioRepository.ListByFuncionario", func(t *testing.T) {
		out, err := NewBeneficiarioRepository(db).ListByFuncionario(ctx, funcionarioID)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Error("ListByFuncionario() devolveu nil, want slice vazio não-nil")
		}
	})

	t.Run("FeriasRepository.ListByFuncionario", func(t *testing.T) {
		out, err := NewFeriasRepository(db).ListByFuncionario(ctx, funcionarioID)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Error("ListByFuncionario() devolveu nil, want slice vazio não-nil")
		}
	})

	t.Run("TransferenciaRepository.ListByFuncionario", func(t *testing.T) {
		out, err := NewTransferenciaRepository(db).ListByFuncionario(ctx, funcionarioID)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Error("ListByFuncionario() devolveu nil, want slice vazio não-nil")
		}
	})

	t.Run("DocumentoRepository.ListByFuncionario", func(t *testing.T) {
		out, err := NewDocumentoRepository(db).ListByFuncionario(ctx, funcionarioID, false)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Error("ListByFuncionario() devolveu nil, want slice vazio não-nil")
		}
	})
}
