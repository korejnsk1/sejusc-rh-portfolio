package validate

import (
	"testing"
	"time"

	"sejuscrh-v4/backend/internal/models"
)

func data(ano, mes, dia int) *models.Date {
	return models.NewDate(time.Date(ano, time.Month(mes), dia, 0, 0, 0, 0, time.UTC))
}

func TestData(t *testing.T) {
	amanha := models.NewDate(time.Now().AddDate(0, 0, 1))

	tests := []struct {
		nome    string
		d       *models.Date
		wantErr bool
	}{
		{"nil (campo ausente) é válido", nil, false},
		{"zero-value é válido (mesmo tratamento de nil)", &models.Date{}, false},
		{"data plausível no passado", data(1990, 5, 10), false},
		{"hoje é válido", models.NewDate(time.Now()), false},
		{"ano exatamente no corte mínimo", data(1900, 1, 1), false},
		{"ano anterior ao corte mínimo (bug real achado em produção: 1111-01-01)", data(1111, 1, 1), true},
		{"data no futuro", amanha, true},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			got := Data(tt.d, "data de nascimento")
			if (got != "") != tt.wantErr {
				t.Errorf("Data(%v) = %q, wantErr %v", tt.d, got, tt.wantErr)
			}
		})
	}
}

func TestPeriodoData(t *testing.T) {
	tests := []struct {
		nome        string
		inicio, fim *models.Date
		wantErr     bool
	}{
		{"ambos nil é válido (nada pra comparar)", nil, nil, false},
		{"só início preenchido é válido", data(2024, 1, 1), nil, false},
		{"só fim preenchido é válido", nil, data(2024, 1, 1), false},
		{"fim depois de início", data(2024, 1, 1), data(2024, 6, 1), false},
		{"fim igual a início", data(2024, 1, 1), data(2024, 1, 1), false},
		{"fim antes de início (bug real achado em produção: estagiário #137)", data(2027, 8, 1), data(2027, 2, 1), true},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			got := PeriodoData(tt.inicio, tt.fim, "início do contrato", "final do contrato")
			if (got != "") != tt.wantErr {
				t.Errorf("PeriodoData(%v, %v) = %q, wantErr %v", tt.inicio, tt.fim, got, tt.wantErr)
			}
		})
	}
}
