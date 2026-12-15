package handlers

import "testing"

func TestFormatarLotacao(t *testing.T) {
	casos := []struct{ executiva, setor, want string }{
		{"SECEX", "GERH", "SECEX/GERH"},
		{"SECEX", "SECEX", "SECEX"},                           // setor de topo: não repete
		{"SECID", "SECID/PAC Alvorada", "SECID/PAC Alvorada"}, // nome legado já traz a executiva
		{"Secid", "SECID/PAC Alvorada", "SECID/PAC Alvorada"},
		{"", "GERH", "GERH"},
		{"", "", ""},
	}
	for _, c := range casos {
		if got := formatarLotacao(c.executiva, c.setor); got != c.want {
			t.Errorf("formatarLotacao(%q, %q) = %q, want %q", c.executiva, c.setor, got, c.want)
		}
	}
}
