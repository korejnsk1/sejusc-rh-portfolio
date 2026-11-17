package frequencia

import (
	"testing"
	"time"
)

func TestNovoRecorte_Validacao(t *testing.T) {
	tests := []struct {
		nome     string
		ano, mes int
		ini, fim int
		querErro bool
	}{
		{"intervalo válido", 2026, 11, 5, 15, false},
		{"um dia só", 2026, 11, 10, 10, false},
		{"mês inteiro", 2026, 11, 1, 30, false},
		{"fim depois do último dia", 2026, 11, 1, 31, true},
		{"fevereiro bissexto aceita 29", 2024, 2, 1, 29, false},
		{"fevereiro comum recusa 29", 2026, 2, 1, 29, true},
		{"início zero", 2026, 11, 0, 10, true},
		{"início maior que fim", 2026, 11, 20, 10, true},
	}
	for _, tt := range tests {
		_, err := NovoRecorte(tt.ano, tt.mes, tt.ini, tt.fim)
		if (err != nil) != tt.querErro {
			t.Errorf("%s: NovoRecorte(%d, %d, %d, %d) erro = %v, querErro = %v", tt.nome, tt.ano, tt.mes, tt.ini, tt.fim, err, tt.querErro)
		}
	}
}

func TestRecorte_LabelSufixoMesInteiro(t *testing.T) {
	r := Recorte{DiaInicio: 5, DiaFim: 15}
	if got := r.Label(11); got != "05/11 a 15/11" {
		t.Errorf("Label = %q", got)
	}
	if got := r.Sufixo(); got != "_05-15" {
		t.Errorf("Sufixo = %q", got)
	}
	if r.MesInteiro(2026, 11) {
		t.Error("05-15 não deveria ser mês inteiro")
	}
	if !(Recorte{DiaInicio: 1, DiaFim: 30}).MesInteiro(2026, 11) {
		t.Error("1-30/11 deveria ser mês inteiro")
	}

	vazio := Recorte{}
	if vazio.Label(11) != "" || vazio.Sufixo() != "" || !vazio.Vazio() {
		t.Error("Recorte{} deveria ser vazio, sem label nem sufixo")
	}
}

func TestPathPDF_RecorteNaoColideComMesInteiro(t *testing.T) {
	inteiro := PathPDF(7, 2026, 11, Recorte{})
	recorte := PathPDF(7, 2026, 11, Recorte{DiaInicio: 5, DiaFim: 15})
	if inteiro != "frequencia/pdf/7/2026-11.pdf" {
		t.Errorf("PathPDF sem recorte mudou: %q", inteiro)
	}
	if recorte != "frequencia/pdf/7/2026-11_05-15.pdf" {
		t.Errorf("PathPDF com recorte = %q", recorte)
	}
}

func TestMontarDiasDoIntervaloComFerias_SoDiasDoRecorte(t *testing.T) {
	r := Recorte{DiaInicio: 5, DiaFim: 15}
	inicio, fim := r.Datas(2026, 11)
	dias := MontarDiasDoIntervaloComFerias(inicio, fim, nil, nil, nil)
	if len(dias) != 11 {
		t.Fatalf("len = %d, want 11", len(dias))
	}
	if dias[0].Data.Day() != 5 || dias[len(dias)-1].Data.Day() != 15 {
		t.Errorf("intervalo = %d..%d, want 5..15", dias[0].Data.Day(), dias[len(dias)-1].Data.Day())
	}

	// Mesma classificação do mês inteiro, dia a dia.
	mes := MontarDiasDoMes(2026, 11, []time.Time{time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)}, nil)
	sub := MontarDiasDoIntervaloComFerias(inicio, fim, []time.Time{time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)}, nil, nil)
	for i, d := range sub {
		if d != mes[i+4] {
			t.Errorf("dia %d: %v != %v", d.Data.Day(), d.Situacao, mes[i+4].Situacao)
		}
	}
}

func TestGerarFolhaFrequenciaPeriodo_GeraPDF(t *testing.T) {
	r := Recorte{DiaInicio: 5, DiaFim: 15}
	inicio, fim := r.Datas(2026, 11)
	dias := MontarDiasDoIntervaloComFerias(inicio, fim, nil, nil, nil)
	pdf, err := GerarFolhaFrequenciaPeriodo(FuncionarioInfo{Nome: "Teste"}, 2026, 11, r.Label(11), dias)
	if err != nil {
		t.Fatal(err)
	}
	if len(pdf) < 4 || string(pdf[:4]) != "%PDF" {
		t.Error("saída não parece um PDF")
	}
}
