package validate

import "testing"

func TestExtensaoDocumento(t *testing.T) {
	tests := []struct {
		nomeArquivo string
		want        string
	}{
		{"foto.JPG", ".jpg"},
		{"documento.PDF", ".pdf"},
		{"arquivo.sem.extensao.docx", ".docx"},
		{"sem_extensao", ""},
	}
	for _, tt := range tests {
		if got := ExtensaoDocumento(tt.nomeArquivo); got != tt.want {
			t.Errorf("ExtensaoDocumento(%q) = %q, want %q", tt.nomeArquivo, got, tt.want)
		}
	}
}

func TestDocumento(t *testing.T) {
	tests := []struct {
		nome         string
		nomeArquivo  string
		tamanhoBytes int64
		querErro     bool
	}{
		{"pdf dentro do limite", "atestado.pdf", 1024, false},
		{"jpg dentro do limite", "foto.jpg", 1024, false},
		{"docx dentro do limite", "declaracao.docx", 1024, false},
		{"extensão não permitida", "script.exe", 1024, true},
		{"sem extensão", "arquivo", 1024, true},
		{"excede o tamanho máximo", "grande.pdf", MaxDocumentoSizeBytes + 1, true},
		{"exatamente no limite de tamanho", "no_limite.pdf", MaxDocumentoSizeBytes, false},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			got := Documento(tt.nomeArquivo, tt.tamanhoBytes)
			if (got != "") != tt.querErro {
				t.Errorf("Documento(%q, %d) = %q, querErro=%v", tt.nomeArquivo, tt.tamanhoBytes, got, tt.querErro)
			}
		})
	}
}
