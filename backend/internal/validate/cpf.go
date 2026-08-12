// Package validate contém validadores de formato para dados de domínio
// (CPF etc.) usados pelos handlers antes de persistir — nunca dentro dos
// repositórios, que só cuidam de criptografia/persistência.
package validate

import "strings"

// CPF valida o formato e os dois dígitos verificadores de um CPF
// brasileiro (algoritmo módulo 11 da Receita Federal). Aceita com ou sem
// pontuação ("123.456.789-00" ou "12345678900"). Retorna false para CPFs
// com todos os dígitos iguais (00000000000, 11111111111 etc.) —
// matematicamente "válidos" pelo algoritmo, mas nunca emitidos de
// verdade; é o erro de digitação mais comum em formulários.
func CPF(raw string) bool {
	digits := onlyDigits(raw)
	if len(digits) != 11 || allSameDigit(digits) {
		return false
	}
	return checkDigit(digits, 9) == digits[9] && checkDigit(digits, 10) == digits[10]
}

func onlyDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func allSameDigit(digits string) bool {
	for i := 1; i < len(digits); i++ {
		if digits[i] != digits[0] {
			return false
		}
	}
	return true
}

// checkDigit calcula o dígito verificador na posição `pos` (9 ou 10) a
// partir dos dígitos anteriores.
func checkDigit(digits string, pos int) byte {
	weight := pos + 1
	sum := 0
	for i := 0; i < pos; i++ {
		sum += int(digits[i]-'0') * weight
		weight--
	}
	rem := sum % 11
	if rem < 2 {
		return '0'
	}
	return byte('0' + (11 - rem))
}
