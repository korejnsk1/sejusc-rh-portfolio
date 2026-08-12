// Package crypto implementa criptografia de campo (field-level encryption)
// para dados sensíveis (CPF, RG, PIS, dados bancários, endereço, telefone,
// etc.) antes de gravá-los no MySQL.
//
// Por quê criptografia por campo e não apenas "disco criptografado"?
// Porque um volume/disco criptografado protege apenas contra roubo físico
// do storage; qualquer acesso à instância do MySQL (dump, backup vazado,
// query direta) ainda expõe os dados em texto claro. Criptografando o
// campo na aplicação, o valor só existe em texto claro em memória do
// backend Go, nunca no banco nem em backups/dumps do banco.
//
// Algoritmo: AES-256-GCM (AEAD) — autenticado, previne adulteração
// silenciosa do ciphertext. Cada valor recebe um nonce aleatório de 12
// bytes, prefixado ao ciphertext antes de armazenar em base64.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

var ErrInvalidCiphertext = errors.New("crypto: ciphertext inválido ou corrompido")

// Encryptor encapsula a chave AES-256 usada para criptografar/decriptografar
// campos sensíveis. É seguro para uso concorrente.
type Encryptor struct {
	gcm cipher.AEAD
}

// NewEncryptor cria um Encryptor a partir de uma chave de exatamente 32
// bytes (AES-256). A chave deve vir de config.Config.FieldEncryptionKey.
func NewEncryptor(key []byte) (*Encryptor, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("crypto: chave deve ter 32 bytes (AES-256), recebeu %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("crypto: falha ao iniciar cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: falha ao iniciar GCM: %w", err)
	}
	return &Encryptor{gcm: gcm}, nil
}

// Encrypt criptografa plaintext e retorna uma string base64 (nonce ||
// ciphertext || tag). String vazia é preservada como string vazia (não
// criptografa "nada" — evita ciphertext desnecessário para campos opcionais
// não preenchidos).
func (e *Encryptor) Encrypt(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	nonce := make([]byte, e.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("crypto: falha ao gerar nonce: %w", err)
	}
	ciphertext := e.gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt reverte Encrypt. String vazia retorna string vazia.
func (e *Encryptor) Decrypt(encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	nonceSize := e.gcm.NonceSize()
	if len(data) < nonceSize {
		return "", ErrInvalidCiphertext
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := e.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", ErrInvalidCiphertext
	}
	return string(plaintext), nil
}

// BlindIndex gera um HMAC-SHA256 determinístico de um valor sensível
// (ex.: CPF) usando uma chave separada da chave de criptografia. Como o
// AES-GCM usa nonce aleatório, o mesmo CPF criptografado duas vezes produz
// ciphertexts diferentes — o que impede buscas ou UNIQUE por igualdade
// direto na coluna criptografada. O blind index resolve isso: é
// determinístico (mesmo valor -> mesmo hash) mas não reversível, e é
// armazenado em uma coluna auxiliar (`*_hash`) usada apenas para
// WHERE/UNIQUE, nunca exibida ao usuário.
func BlindIndex(key []byte, value string) string {
	if value == "" {
		return ""
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(normalize(value)))
	return hex.EncodeToString(mac.Sum(nil))
}

// normalize remove variações irrelevantes (ex.: pontuação de CPF) antes de
// calcular o blind index, para que "123.456.789-00" e "12345678900" gerem o
// mesmo índice.
func normalize(value string) string {
	out := make([]byte, 0, len(value))
	for _, r := range value {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			out = append(out, byte(r))
		}
	}
	return string(out)
}
