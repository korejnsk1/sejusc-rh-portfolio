package models

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// Date representa uma coluna SQL do tipo DATE (sem hora) — data de
// nascimento, data de admissão, período de férias, etc. Serializa em JSON
// como "2006-01-02", ao contrário do formato padrão de time.Time
// (RFC3339, que exige hora/fuso e forçaria o frontend a mandar valores
// artificiais tipo "2015-05-10T00:00:00Z" para um campo que é só uma
// data). Implementa sql.Scanner/driver.Valuer para funcionar direto com
// sqlx nos campos *Date dos modelos — não precisa de um tipo Row
// separado só por causa de datas.
type Date struct {
	time.Time
}

const dateLayout = "2006-01-02"

func NewDate(t time.Time) *Date { return &Date{Time: t} }

func (d Date) MarshalJSON() ([]byte, error) {
	// Espelha Value(): uma Date zerada (time.Time{}) representa "sem
	// data", o mesmo caso que um *Date nil — sem essa checagem, um *Date
	// não-nil mas com Time zero (ex.: veio de um UnmarshalJSON de "null",
	// que aloca a struct antes de zerá-la) serializaria como "0001-01-01"
	// em vez de null.
	if d.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + d.Format(dateLayout) + `"`), nil
}

func (d *Date) UnmarshalJSON(data []byte) error {
	s := string(data)
	if s == "null" || s == `""` {
		d.Time = time.Time{}
		return nil
	}
	if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' {
		return fmt.Errorf("models: data deve ser uma string no formato AAAA-MM-DD, recebeu %s", s)
	}
	t, err := time.Parse(dateLayout, s[1:len(s)-1])
	if err != nil {
		return fmt.Errorf("models: data inválida (use AAAA-MM-DD): %w", err)
	}
	d.Time = t
	return nil
}

// Scan implementa sql.Scanner — o driver MySQL (com parseTime=true)
// entrega colunas DATE/DATETIME já como time.Time.
func (d *Date) Scan(value any) error {
	if value == nil {
		d.Time = time.Time{}
		return nil
	}
	t, ok := value.(time.Time)
	if !ok {
		return fmt.Errorf("models: Scan de Date esperava time.Time, recebeu %T", value)
	}
	d.Time = t
	return nil
}

// Value implementa driver.Valuer. Receiver ponteiro de propósito: o
// campo nos modelos é sempre *Date (nullable) — quando nil, o valor SQL
// deve ser NULL, nunca um deref de ponteiro nulo.
func (d *Date) Value() (driver.Value, error) {
	if d == nil || d.Time.IsZero() {
		return nil, nil
	}
	return d.Time, nil
}
