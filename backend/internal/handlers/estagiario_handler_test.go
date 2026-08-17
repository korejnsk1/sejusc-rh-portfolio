package handlers

import (
	"testing"
	"time"

	"sejuscrh-v4/backend/internal/models"
)

func dataTeste(ano, mes, dia int) *models.Date {
	return models.NewDate(time.Date(ano, time.Month(mes), dia, 0, 0, 0, 0, time.UTC))
}

func TestPeriodosEstagiarioInvalidos(t *testing.T) {
	tests := []struct {
		nome    string
		e       models.Estagiario
		wantErr bool
	}{
		{"nenhuma data preenchida é válido", models.Estagiario{}, false},
		{
			"contrato em ordem é válido",
			models.Estagiario{InicioContrato: dataTeste(2024, 1, 1), FinalContrato: dataTeste(2024, 12, 31)},
			false,
		},
		{
			// Bug real de dado achado em produção (estagiário #137, ver
			// BACKLOG.md item 11): final_contrato antes de inicio_contrato,
			// digitação trocando o mês.
			"contrato invertido é inválido",
			models.Estagiario{InicioContrato: dataTeste(2027, 8, 1), FinalContrato: dataTeste(2027, 2, 1)},
			true,
		},
		{
			"curso invertido é inválido mesmo com contrato em ordem",
			models.Estagiario{
				InicioContrato: dataTeste(2024, 1, 1), FinalContrato: dataTeste(2024, 12, 31),
				DataInicioCurso: dataTeste(2024, 6, 1), DataFimCurso: dataTeste(2024, 1, 1),
			},
			true,
		},
		{
			"estágio invertido é inválido",
			models.Estagiario{DataInicioEstagio: dataTeste(2024, 6, 1), DataFimEstagio: dataTeste(2024, 1, 1)},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.nome, func(t *testing.T) {
			got := periodosEstagiarioInvalidos(&tt.e)
			if (got != "") != tt.wantErr {
				t.Errorf("periodosEstagiarioInvalidos(%+v) = %q, wantErr %v", tt.e, got, tt.wantErr)
			}
		})
	}
}
