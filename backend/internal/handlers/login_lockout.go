package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

// loginLockout bloqueia temporariamente uma CONTA (não um IP — ver
// middleware.RateLimiter para isso) depois de várias tentativas de login
// seguidas com senha errada — defesa contra força bruta focada num único
// CPF, que um atacante poderia tentar contornar o rate limit por IP
// simplesmente trocando de endereço a cada tentativa.
//
// Em memória, thread-safe, zera ao reiniciar o processo — suficiente pro
// caso de uso (não precisa sobreviver a um restart do backend; se
// precisasse, viraria uma tabela no banco). A chave nunca é o CPF em
// claro: é um SHA-256 dele (não precisa ser HMAC-keyed como
// crypto.BlindIndex — essa chave só existe em memória de processo,
// nunca é persistida, exposta em log nem acessível por API alguma; o
// objetivo aqui é só não deixar um CPF em claro boiando num mapa em
// memória por conveniência, não resistir a um ataque de dicionário
// offline como o blind index do banco precisa resistir).
type loginLockout struct {
	mu     sync.Mutex
	contas map[string]*tentativasConta
}

type tentativasConta struct {
	falhas       int
	ultimaFalha  time.Time
	bloqueadoAte time.Time
}

const (
	loginMaxTentativas    = 5
	loginJanelaTentativas = 15 * time.Minute // sem falha nova nesse tempo, a contagem reseta
	loginDuracaoBloqueio  = 15 * time.Minute
)

func newLoginLockout() *loginLockout {
	ll := &loginLockout{contas: make(map[string]*tentativasConta)}
	go ll.limpezaPeriodica()
	return ll
}

func chaveLockout(cpf string) string {
	soma := sha256.Sum256([]byte(cpf))
	return hex.EncodeToString(soma[:])
}

// bloqueado checa SEM registrar tentativa nenhuma — chamado antes de
// validar a senha, pra nem gastar um bcrypt.CompareHashAndPassword (que é
// deliberadamente lento) numa conta já bloqueada.
func (ll *loginLockout) bloqueado(cpf string) (bool, time.Duration) {
	ll.mu.Lock()
	defer ll.mu.Unlock()
	info, ok := ll.contas[chaveLockout(cpf)]
	if !ok {
		return false, 0
	}
	if restante := time.Until(info.bloqueadoAte); restante > 0 {
		return true, restante
	}
	return false, 0
}

// registrarFalha soma uma tentativa errada; bloqueia a conta se atingir
// o limite. Reseta a contagem sozinha se a última falha foi há mais de
// loginJanelaTentativas — evita que uma pessoa que erra a senha 1x por
// semana acabe bloqueada por "acúmulo" de falhas espalhadas no tempo.
func (ll *loginLockout) registrarFalha(cpf string) {
	ll.mu.Lock()
	defer ll.mu.Unlock()
	chave := chaveLockout(cpf)
	info, ok := ll.contas[chave]
	if !ok || time.Since(info.ultimaFalha) > loginJanelaTentativas {
		info = &tentativasConta{}
		ll.contas[chave] = info
	}
	info.falhas++
	info.ultimaFalha = time.Now()
	if info.falhas >= loginMaxTentativas {
		info.bloqueadoAte = time.Now().Add(loginDuracaoBloqueio)
	}
}

// registrarSucesso zera qualquer histórico de falhas — um login correto
// prova que é o dono da conta tentando, não um ataque em andamento.
func (ll *loginLockout) registrarSucesso(cpf string) {
	ll.mu.Lock()
	defer ll.mu.Unlock()
	delete(ll.contas, chaveLockout(cpf))
}

func (ll *loginLockout) limpezaPeriodica() {
	ticker := time.NewTicker(10 * time.Minute)
	for range ticker.C {
		ll.mu.Lock()
		limite := time.Now().Add(-1 * time.Hour)
		for chave, info := range ll.contas {
			if info.ultimaFalha.Before(limite) && time.Now().After(info.bloqueadoAte) {
				delete(ll.contas, chave)
			}
		}
		ll.mu.Unlock()
	}
}
