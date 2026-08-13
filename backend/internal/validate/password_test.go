package validate

import "testing"

func TestPassword(t *testing.T) {
	tests := []struct {
		nome     string
		senha    string
		querErro bool
	}{
		{"tamanho mínimo exato (8)", "12345678", false},
		{"tamanho máximo exato (72)", stringOfLen(72), false},
		{"curta demais (7)", "1234567", true},
		{"longa demais (73) — bcrypt trunca/erra acima de 72 bytes", stringOfLen(73), true},
		{"vazia", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			got := Password(tt.senha)
			if (got != "") != tt.querErro {
				t.Errorf("Password(len=%d) = %q, querErro=%v", len(tt.senha), got, tt.querErro)
			}
		})
	}
}

func stringOfLen(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}
