package main

import (
	"strings"
	"testing"
)

func TestIMC(t *testing.T) {
	imc, err := IMC(72.5, 1.72)
	if err != nil || imc != 24.5 {
		t.Fatalf("IMC(72.5,1.72)=%v,%v; esperado 24.5", imc, err)
	}
	if _, err := IMC(0, 1.72); err == nil {
		t.Fatal("peso zero deveria dar erro")
	}
	if FaixaIMC(24.5) != "18,5 a 24,9" || FaixaIMC(31) != "30 ou mais" {
		t.Fatal("faixas do IMC incorretas")
	}
}

func TestAvaliarExame(t *testing.T) {
	dentro := AvaliarExame(Exame{Nome: "Glicemia", Valor: 98, Min: 70, Max: 99})
	if dentro.Situacao != "dentro" || dentro.Desvio != 0 {
		t.Fatalf("glicemia: %+v", dentro)
	}
	acima := AvaliarExame(Exame{Nome: "LDL", Valor: 145, Min: 0, Max: 130})
	if acima.Situacao != "acima" || acima.Desvio != 15 {
		t.Fatalf("LDL: %+v", acima)
	}
	abaixo := AvaliarExame(Exame{Nome: "Vitamina D", Valor: 18, Min: 30, Max: 100})
	if abaixo.Situacao != "abaixo" || abaixo.Desvio != 12 {
		t.Fatalf("vitamina D: %+v", abaixo)
	}
}

func TestHabitoEAnaliseDemo(t *testing.T) {
	r, err := Analisar(ProntuarioDemo(), DataDemo)
	if err != nil {
		t.Fatal(err)
	}
	if r.ForaDaFaixa != 2 || len(r.Exames) != 4 {
		t.Fatalf("fora da faixa=%d exames=%d", r.ForaDaFaixa, len(r.Exames))
	}
	if r.Habitos[0].Feitos != 5 || r.Habitos[0].Adesao != 71.4 {
		t.Fatalf("caminhada: %+v", r.Habitos[0])
	}
	if r.AdesaoMedia != 76.2 {
		t.Fatalf("adesão média=%v; esperado 76.2", r.AdesaoMedia)
	}
	if r.ProximaConsulta == nil || r.ProximaConsulta.Especialidade != "Clínico geral" || r.ProximaConsulta.DiasAte != 5 {
		t.Fatalf("próxima consulta: %+v", r.ProximaConsulta)
	}
	if !strings.Contains(r.Ressalva, "não substitui médico") {
		t.Fatal("ressalva ausente")
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := RodarDemo(), RodarDemo()
	if a != b {
		t.Fatal("demo não é determinística")
	}
	for _, trecho := range []string{"IMC: 24.5", "Fora da faixa informada: 2 de 4", "daqui a 5 dias", "não substitui médico"} {
		if !strings.Contains(a, trecho) {
			t.Fatalf("demo sem %q:\n%s", trecho, a)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.Contains(g, "Colesterol LDL") || !strings.Contains(g, "71.4%") {
		t.Fatal("gráfico inesperado")
	}
}
