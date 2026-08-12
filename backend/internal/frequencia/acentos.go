package frequencia

// semAcento mapeia as letras acentuadas do português pro equivalente sem
// acento — usado ao montar nomes de arquivo (ver storage.go e
// internal/handlers/frequencia_handler.go). Sem isso, "João da Conceição"
// virava "Joo_da_Conceio.pdf" (letras acentuadas simplesmente descartadas
// em vez de substituídas) — nome de arquivo confuso pra qualquer
// funcionário com nome acentuado, a norma e não a exceção em nomes
// brasileiros.
var semAcento = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a',
	'Á': 'A', 'À': 'A', 'Â': 'A', 'Ã': 'A', 'Ä': 'A',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'É': 'E', 'È': 'E', 'Ê': 'E', 'Ë': 'E',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'Í': 'I', 'Ì': 'I', 'Î': 'I', 'Ï': 'I',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'Ó': 'O', 'Ò': 'O', 'Ô': 'O', 'Õ': 'O', 'Ö': 'O',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
	'Ú': 'U', 'Ù': 'U', 'Û': 'U', 'Ü': 'U',
	'ç': 'c', 'Ç': 'C', 'ñ': 'n', 'Ñ': 'N',
}

// RemoverAcentos substitui cada letra acentuada pelo equivalente sem
// acento, rune a rune. Não remove nada — quem quiser filtrar caracteres
// não alfanuméricos faz isso depois, com o resultado já sem acento.
func RemoverAcentos(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if repl, ok := semAcento[r]; ok {
			r = repl
		}
		out = append(out, r)
	}
	return string(out)
}
