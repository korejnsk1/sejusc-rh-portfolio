package frequencia

import "testing"

func TestRemoverAcentos(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		// Caso real que motivou a função: nome perdia as letras
		// acentuadas inteiras em vez de virar o equivalente sem acento
		// (ver comentário no topo de acentos.go).
		{"João da Conceição", "Joao da Conceicao"},
		{"José André Antônio", "Jose Andre Antonio"},
		{"Núñez", "Nunez"},
		{"SECEX/ASCIN", "SECEX/ASCIN"}, // sem acento — passa direto
		{"", ""},
		{"àáâãäÀÁÂÃÄ", "aaaaaAAAAA"},
		{"èéêëÈÉÊË", "eeeeEEEE"},
		{"ìíîïÌÍÎÏ", "iiiiIIII"},
		{"òóôõöÒÓÔÕÖ", "oooooOOOOO"},
		{"ùúûüÙÚÛÜ", "uuuuUUUU"},
		{"çÇñÑ", "cCnN"},
	}
	for _, tt := range tests {
		if got := RemoverAcentos(tt.in); got != tt.want {
			t.Errorf("RemoverAcentos(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
