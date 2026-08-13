package handlers

import (
	"testing"
	"time"
)

func TestLoginLockout_BloqueiaAposMaximoDeFalhas(t *testing.T) {
	ll := newLoginLockout()
	cpf := "12345678900"

	for i := 0; i < loginMaxTentativas-1; i++ {
		if bloqueado, _ := ll.bloqueado(cpf); bloqueado {
			t.Fatalf("não deveria estar bloqueado após só %d falha(s)", i)
		}
		ll.registrarFalha(cpf)
	}
	if bloqueado, _ := ll.bloqueado(cpf); bloqueado {
		t.Fatalf("ainda não deveria estar bloqueado com %d falhas (limite é %d)", loginMaxTentativas-1, loginMaxTentativas)
	}

	ll.registrarFalha(cpf) // agora bate loginMaxTentativas
	bloqueado, restante := ll.bloqueado(cpf)
	if !bloqueado {
		t.Fatalf("deveria estar bloqueado após %d falhas seguidas", loginMaxTentativas)
	}
	if restante <= 0 || restante > loginDuracaoBloqueio {
		t.Errorf("tempo restante de bloqueio = %v, esperado entre 0 e %v", restante, loginDuracaoBloqueio)
	}
}

func TestLoginLockout_ContasDiferentesNaoSeAfetam(t *testing.T) {
	ll := newLoginLockout()
	for i := 0; i < loginMaxTentativas; i++ {
		ll.registrarFalha("cpf-alvo")
	}
	if bloqueado, _ := ll.bloqueado("cpf-alvo"); !bloqueado {
		t.Fatal("cpf-alvo deveria estar bloqueado")
	}
	if bloqueado, _ := ll.bloqueado("cpf-outro"); bloqueado {
		t.Error("cpf-outro não deveria ser afetado pelas falhas de cpf-alvo")
	}
}

func TestLoginLockout_SucessoZeraContagem(t *testing.T) {
	ll := newLoginLockout()
	cpf := "12345678900"
	for i := 0; i < loginMaxTentativas-1; i++ {
		ll.registrarFalha(cpf)
	}
	ll.registrarSucesso(cpf)

	// Depois de um sucesso, a contagem deveria ter zerado — mais
	// (loginMaxTentativas-1) falhas não deveriam ser suficientes pra
	// bloquear (precisaria de loginMaxTentativas NOVAS falhas).
	for i := 0; i < loginMaxTentativas-1; i++ {
		ll.registrarFalha(cpf)
	}
	if bloqueado, _ := ll.bloqueado(cpf); bloqueado {
		t.Error("login bem-sucedido deveria ter zerado a contagem de falhas anteriores")
	}
}

func TestLoginLockout_JanelaDeTentativasReseta(t *testing.T) {
	ll := newLoginLockout()
	cpf := "12345678900"
	for i := 0; i < loginMaxTentativas-1; i++ {
		ll.registrarFalha(cpf)
	}

	// Simula que a última falha foi há mais tempo que a janela de
	// tentativas — a próxima falha deveria começar a contagem do zero,
	// não continuar de onde parou.
	ll.mu.Lock()
	ll.contas[chaveLockout(cpf)].ultimaFalha = time.Now().Add(-2 * loginJanelaTentativas)
	ll.mu.Unlock()

	ll.registrarFalha(cpf)
	if bloqueado, _ := ll.bloqueado(cpf); bloqueado {
		t.Error("falha após a janela de tentativas expirar deveria reiniciar a contagem, não bloquear direto")
	}
}

func TestChaveLockout_NuncaGuardaCPFEmClaro(t *testing.T) {
	cpf := "12345678900"
	chave := chaveLockout(cpf)
	if chave == cpf {
		t.Fatal("chaveLockout deveria transformar o CPF, não devolvê-lo em claro")
	}
	if len(chave) != 64 { // hex de SHA-256
		t.Errorf("len(chaveLockout(...)) = %d, want 64", len(chave))
	}
	// Determinístico: mesmo CPF sempre gera a mesma chave (senão
	// registrarFalha/bloqueado nunca bateriam pro mesmo CPF).
	if chaveLockout(cpf) != chave {
		t.Error("chaveLockout deveria ser determinístico para o mesmo CPF")
	}
}
