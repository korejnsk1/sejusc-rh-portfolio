package main

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// TestGerarSenhaAleatoria garante que cada chamada produz uma senha do
// tamanho esperado, só com caracteres do charset definido, e que chamadas
// sucessivas não repetem (senha individual por usuário — não uma senha
// compartilhada).
func TestGerarSenhaAleatoria(t *testing.T) {
	vistas := map[string]bool{}
	for i := 0; i < 50; i++ {
		senha, err := gerarSenhaAleatoria()
		if err != nil {
			t.Fatalf("gerarSenhaAleatoria: %v", err)
		}
		if len(senha) != senhaGeradaTamanho {
			t.Fatalf("senha %q tem tamanho %d, esperado %d", senha, len(senha), senhaGeradaTamanho)
		}
		for _, c := range senha {
			if !strings.ContainsRune(senhaGeradaCharset, c) {
				t.Fatalf("senha %q contém caractere fora do charset: %q", senha, c)
			}
		}
		if vistas[senha] {
			t.Fatalf("senha %q repetida entre chamadas — não deveria colidir em 50 gerações", senha)
		}
		vistas[senha] = true
	}
}

// TestNovaSenhaHash garante que: (1) o hash bcrypt retornado realmente
// autentica a senha em texto puro gerada pra aquele usuário; (2) usuários
// diferentes recebem senhas diferentes (não uma senha padrão compartilhada);
// (3) o relatório acumulado não inclui CPF, só nome e matrícula.
func TestNovaSenhaHash(t *testing.T) {
	imp := &importer{}

	hash1, err := imp.novaSenhaHash("Fulano de Tal", "MAT001")
	if err != nil {
		t.Fatalf("novaSenhaHash usuario 1: %v", err)
	}
	hash2, err := imp.novaSenhaHash("Ciclana da Silva", "MAT002")
	if err != nil {
		t.Fatalf("novaSenhaHash usuario 2: %v", err)
	}

	if len(imp.senhasGeradas) != 2 {
		t.Fatalf("esperava 2 entradas em senhasGeradas, tem %d", len(imp.senhasGeradas))
	}

	r1, r2 := imp.senhasGeradas[0], imp.senhasGeradas[1]

	if r1.Nome != "Fulano de Tal" || r1.Matricula != "MAT001" {
		t.Fatalf("relatório 1 inesperado: %+v", r1)
	}
	if r2.Nome != "Ciclana da Silva" || r2.Matricula != "MAT002" {
		t.Fatalf("relatório 2 inesperado: %+v", r2)
	}

	if r1.Senha == r2.Senha {
		t.Fatalf("senhas dos dois usuários deveriam ser diferentes, ambas vieram %q", r1.Senha)
	}

	// O hash bcrypt de cada usuário só pode validar a própria senha em
	// texto puro — nunca a do outro usuário.
	if err := bcrypt.CompareHashAndPassword([]byte(hash1), []byte(r1.Senha)); err != nil {
		t.Fatalf("hash1 não valida a própria senha gerada: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash2), []byte(r2.Senha)); err != nil {
		t.Fatalf("hash2 não valida a própria senha gerada: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash1), []byte(r2.Senha)); err == nil {
		t.Fatalf("hash1 não deveria validar a senha do usuário 2")
	}

	// relatorioSenha não tem (e não deve ter) campo de CPF.
	rt := reflect.TypeOf(r1)
	for i := 0; i < rt.NumField(); i++ {
		if strings.EqualFold(rt.Field(i).Name, "cpf") {
			t.Fatalf("relatorioSenha não deve expor CPF, encontrou campo %q", rt.Field(i).Name)
		}
	}
}
