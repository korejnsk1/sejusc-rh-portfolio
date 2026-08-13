package validate

import "testing"

func TestCPF(t *testing.T) {
	tests := []struct {
		nome string
		cpf  string
		want bool
	}{
		// CPFs de exemplo publicamente conhecidos (não pertencem a
		// ninguém real) — os mesmos já usados em .env.example
		// (SEED_ADMIN_CPF) e no exemplo de estagiário em API.md.
		{"válido, com pontuação", "111.444.777-35", true},
		{"válido, só dígitos", "11144477735", true},
		{"válido, outro exemplo conhecido", "529.982.247-25", true},

		{"dígito verificador errado", "111.444.777-36", false},
		{"todos os dígitos iguais (000)", "000.000.000-00", false},
		{"todos os dígitos iguais (111)", "111.111.111-11", false},
		{"curto demais", "123.456.789", false},
		{"longo demais", "111.444.777-355", false},
		{"vazio", "", false},
		{"só letras", "abc.def.ghi-jk", false},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			if got := CPF(tt.cpf); got != tt.want {
				t.Errorf("CPF(%q) = %v, want %v", tt.cpf, got, tt.want)
			}
		})
	}
}
