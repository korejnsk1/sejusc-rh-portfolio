package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDate_MarshalJSON(t *testing.T) {
	tests := []struct {
		nome string
		d    Date
		want string
	}{
		{"data normal", Date{Time: time.Date(2026, 8, 13, 0, 0, 0, 0, time.UTC)}, `"2026-08-13"`},
		{"zero value vira null", Date{}, `null`},
	}
	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			got, err := tt.d.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("MarshalJSON() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestDate_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		nome     string
		input    string
		wantZero bool
		wantErr  bool
	}{
		{"data válida AAAA-MM-DD", `"2026-08-13"`, false, false},
		{"null vira zero value", `null`, true, false},
		{"string vazia vira zero value", `""`, true, false},
		{"RFC3339 é rejeitado (não é o formato deste tipo)", `"2026-08-13T00:00:00Z"`, false, true},
		{"formato totalmente inválido", `"não é uma data"`, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			var d Date
			err := d.UnmarshalJSON([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Fatalf("UnmarshalJSON(%s) erro = %v, wantErr = %v", tt.input, err, tt.wantErr)
			}
			if err == nil && d.IsZero() != tt.wantZero {
				t.Errorf("UnmarshalJSON(%s): IsZero() = %v, want %v", tt.input, d.IsZero(), tt.wantZero)
			}
		})
	}
}

func TestDate_RoundtripViaEncodingJSON(t *testing.T) {
	// Confirma que os dois métodos batem entre si (regressão pro bug já
	// corrigido uma vez: MarshalJSON não tratava zero value como null,
	// inconsistente com Value()).
	type registro struct {
		Data *Date `json:"data"`
	}

	original := registro{Data: NewDate(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))}
	raw, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var voltou registro
	if err := json.Unmarshal(raw, &voltou); err != nil {
		t.Fatal(err)
	}
	if !voltou.Data.Time.Equal(original.Data.Time) {
		t.Errorf("roundtrip: %v != %v", voltou.Data.Time, original.Data.Time)
	}

	// Nuance de encoding/json: pra um campo *Date, o pacote trata o
	// literal `null` ANTES de chamar Date.UnmarshalJSON — o ponteiro vai
	// direto pra nil, o método customizado nunca é invocado (só seria
	// invocado se o campo já viesse alocado). Date.UnmarshalJSON também
	// sabe tratar "null" sozinho (ver TestDate_UnmarshalJSON), mas isso só
	// importa quando alguém chama UnmarshalJSON diretamente numa Date já
	// existente — não no caminho padrão de um ponteiro *Date num struct.
	// O resto do código já assume isso (checa `!= nil`, nunca `.IsZero()`
	// num ponteiro potencialmente nil), então nil aqui é o comportamento
	// certo, não um bug.
	var comNull registro
	if err := json.Unmarshal([]byte(`{"data":null}`), &comNull); err != nil {
		t.Fatal(err)
	}
	if comNull.Data != nil {
		t.Errorf("data:null num campo *Date deveria virar nil, got %v", comNull.Data)
	}
}

func TestDate_Scan(t *testing.T) {
	t.Run("time.Time vira Date", func(t *testing.T) {
		var d Date
		src := time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC)
		if err := d.Scan(src); err != nil {
			t.Fatal(err)
		}
		if !d.Time.Equal(src) {
			t.Errorf("Scan: %v != %v", d.Time, src)
		}
	})
	t.Run("nil vira zero value", func(t *testing.T) {
		var d Date
		if err := d.Scan(nil); err != nil {
			t.Fatal(err)
		}
		if !d.IsZero() {
			t.Error("Scan(nil) deveria deixar Date zerada")
		}
	})
	t.Run("tipo inesperado retorna erro", func(t *testing.T) {
		var d Date
		if err := d.Scan("2026-05-10"); err == nil {
			t.Error("Scan(string) deveria falhar — driver com parseTime=true sempre entrega time.Time")
		}
	})
}

func TestDate_Value(t *testing.T) {
	t.Run("data normal vira time.Time", func(t *testing.T) {
		d := NewDate(time.Date(2026, 5, 10, 0, 0, 0, 0, time.UTC))
		v, err := d.Value()
		if err != nil {
			t.Fatal(err)
		}
		got, ok := v.(time.Time)
		if !ok {
			t.Fatalf("Value() tipo = %T, want time.Time", v)
		}
		if !got.Equal(d.Time) {
			t.Errorf("Value() = %v, want %v", got, d.Time)
		}
	})
	t.Run("ponteiro nil vira NULL", func(t *testing.T) {
		var d *Date
		v, err := d.Value()
		if err != nil {
			t.Fatal(err)
		}
		if v != nil {
			t.Errorf("Value() de *Date nil = %v, want nil", v)
		}
	})
	t.Run("zero value vira NULL", func(t *testing.T) {
		d := &Date{}
		v, err := d.Value()
		if err != nil {
			t.Fatal(err)
		}
		if v != nil {
			t.Errorf("Value() de Date zero value = %v, want nil", v)
		}
	})
}
