package crypto

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func key32(seed byte) []byte {
	k := make([]byte, 32)
	for i := range k {
		k[i] = seed + byte(i)
	}
	return k
}

func TestNewEncryptor_ValidaTamanhoDaChave(t *testing.T) {
	if _, err := NewEncryptor(key32(1)); err != nil {
		t.Fatalf("chave de 32 bytes deveria ser aceita, erro: %v", err)
	}
	for _, n := range []int{0, 16, 24, 31, 33, 64} {
		if _, err := NewEncryptor(make([]byte, n)); err == nil {
			t.Errorf("chave de %d bytes deveria ser rejeitada", n)
		}
	}
}

func TestEncryptDecrypt_Roundtrip(t *testing.T) {
	enc, err := NewEncryptor(key32(1))
	if err != nil {
		t.Fatal(err)
	}

	textos := []string{
		"12345678909",
		"Rua das Flores, 123 - Manaus/AM",
		"texto com acentuação: João, Conceição, José",
		strings.Repeat("x", 5000), // texto longo — garante que não trunca
	}
	for _, plaintext := range textos {
		ciphertext, err := enc.Encrypt(plaintext)
		if err != nil {
			t.Fatalf("Encrypt(%q): %v", plaintext, err)
		}
		if ciphertext == plaintext {
			t.Fatalf("Encrypt(%q) devolveu o texto em claro sem transformar", plaintext)
		}
		got, err := enc.Decrypt(ciphertext)
		if err != nil {
			t.Fatalf("Decrypt: %v", err)
		}
		if got != plaintext {
			t.Errorf("roundtrip = %q, want %q", got, plaintext)
		}
	}
}

func TestEncrypt_StringVaziaPreservada(t *testing.T) {
	enc, err := NewEncryptor(key32(1))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := enc.Encrypt("")
	if err != nil {
		t.Fatal(err)
	}
	if ciphertext != "" {
		t.Errorf("Encrypt(\"\") = %q, want \"\" (string vazia não deve virar ciphertext)", ciphertext)
	}
	got, err := enc.Decrypt("")
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Errorf("Decrypt(\"\") = %q, want \"\"", got)
	}
}

func TestEncrypt_NoncesDiferentesPorChamada(t *testing.T) {
	// Mesmo plaintext, duas chamadas: o ciphertext deve ser diferente
	// (nonce aleatório) — é isso que exige o blind index separado pra
	// permitir busca/unicidade (ver crypto_test para BlindIndex).
	enc, err := NewEncryptor(key32(1))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := enc.Encrypt("mesmo valor")
	b, _ := enc.Encrypt("mesmo valor")
	if a == b {
		t.Error("dois Encrypt() do mesmo valor produziram o mesmo ciphertext — nonce não está variando")
	}
}

func TestDecrypt_ChaveErradaFalha(t *testing.T) {
	encA, _ := NewEncryptor(key32(1))
	encB, _ := NewEncryptor(key32(2))

	ciphertext, err := encA.Encrypt("dado sensível")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := encB.Decrypt(ciphertext); err == nil {
		t.Error("Decrypt com chave diferente da que criptografou deveria falhar, não falhou")
	}
}

func TestDecrypt_CiphertextAdulteradoFalha(t *testing.T) {
	// AES-GCM é autenticado — qualquer byte alterado no ciphertext deve
	// invalidar a tag, não decriptar "errado" silenciosamente.
	enc, err := NewEncryptor(key32(1))
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := enc.Encrypt("dado sensível")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xFF // inverte o último byte (parte da tag/ciphertext)
	adulterado := base64.StdEncoding.EncodeToString(raw)

	if _, err := enc.Decrypt(adulterado); err == nil {
		t.Error("Decrypt de ciphertext adulterado deveria falhar, não falhou")
	}
}

func TestDecrypt_Base64Invalido(t *testing.T) {
	enc, err := NewEncryptor(key32(1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := enc.Decrypt("isto não é base64 válido!!!"); err == nil {
		t.Error("Decrypt de base64 inválido deveria falhar, não falhou")
	}
}

func TestBlindIndex_DeterministicoParaMesmoValor(t *testing.T) {
	k := key32(3)
	a := BlindIndex(k, "12345678909")
	b := BlindIndex(k, "12345678909")
	if a != b {
		t.Error("BlindIndex do mesmo valor com a mesma chave deveria ser idêntico")
	}
}

func TestBlindIndex_IgnoraPontuacaoDoCPF(t *testing.T) {
	k := key32(3)
	comPontuacao := BlindIndex(k, "123.456.789-09")
	semPontuacao := BlindIndex(k, "12345678909")
	if comPontuacao != semPontuacao {
		t.Error("BlindIndex deveria normalizar pontuação — \"123.456.789-09\" e \"12345678909\" deveriam gerar o mesmo hash")
	}
}

func TestBlindIndex_ValoresDiferentesGeramHashesDiferentes(t *testing.T) {
	k := key32(3)
	a := BlindIndex(k, "11144477735")
	b := BlindIndex(k, "52998224725")
	if a == b {
		t.Error("BlindIndex de CPFs diferentes não deveria colidir")
	}
}

func TestBlindIndex_ChavesDiferentesGeramHashesDiferentes(t *testing.T) {
	valor := "12345678909"
	a := BlindIndex(key32(1), valor)
	b := BlindIndex(key32(2), valor)
	if a == b {
		t.Error("BlindIndex do mesmo valor com chaves diferentes não deveria colidir")
	}
}

func TestBlindIndex_ValorVazio(t *testing.T) {
	if got := BlindIndex(key32(1), ""); got != "" {
		t.Errorf("BlindIndex(\"\") = %q, want \"\"", got)
	}
}

func TestBlindIndex_FormatoHexSHA256(t *testing.T) {
	// 32 bytes de SHA-256, em hex = 64 caracteres.
	h := BlindIndex(key32(1), "valor qualquer")
	if len(h) != 64 {
		t.Errorf("len(BlindIndex(...)) = %d, want 64 (hex de HMAC-SHA256)", len(h))
	}
	if bytes.ContainsAny([]byte(h), "GHIJKLMNOPQRSTUVWXYZ") {
		t.Errorf("BlindIndex(...) = %q não parece hex minúsculo", h)
	}
}
