package main

import "fmt"

// Dados fictícios e fixos da demo (offline, determinística).
const DataDemo = "2026-12-15"

func ProntuarioDemo() Prontuario {
	return Prontuario{
		Paciente: "Paciente de exemplo",
		PesoKg:   72.5,
		AlturaM:  1.72,
		Exames: []Exame{
			{Nome: "Glicemia em jejum", Valor: 98, Unidade: "mg/dL", Min: 70, Max: 99, Data: "2026-11-20"},
			{Nome: "Colesterol LDL", Valor: 145, Unidade: "mg/dL", Min: 0, Max: 130, Data: "2026-11-20"},
			{Nome: "Vitamina D", Valor: 18, Unidade: "ng/mL", Min: 30, Max: 100, Data: "2026-11-20"},
			{Nome: "Hemoglobina", Valor: 14.2, Unidade: "g/dL", Min: 12, Max: 16, Data: "2026-11-20"},
		},
		Consultas: []Consulta{
			{Especialidade: "Clínico geral", Data: "2026-12-20", Local: "UBS do bairro"},
			{Especialidade: "Dentista", Data: "2027-01-12", Local: "Clínica Sorriso"},
			{Especialidade: "Oftalmologista", Data: "2026-10-05", Local: "Instituto da Visão"},
		},
		Habitos: []Habito{
			{Nome: "Caminhada 30 min", Meta: "5x por semana", Registros: []bool{true, true, false, true, true, false, true}},
			{Nome: "Dormir antes das 23h", Meta: "todo dia", Registros: []bool{true, false, true, true, true, true, true}},
			{Nome: "Beber 2 L de água", Meta: "todo dia", Registros: []bool{true, true, true, false, true, true, false}},
		},
	}
}

func RodarDemo() string {
	r, _ := Analisar(ProntuarioDemo(), DataDemo)
	s := fmt.Sprintf("ARA 521 — Saúde Pessoal (demo local, dados fictícios)\n")
	s += fmt.Sprintf("Paciente: %s · referência %s\n", r.Paciente, DataDemo)
	s += fmt.Sprintf("IMC: %.1f (faixa %s) — referência populacional, não diagnóstico\n", r.IMC, r.IMCFaixa)
	s += "Exames (comparados à faixa informada no arquivo):\n"
	for _, e := range r.Exames {
		s += fmt.Sprintf("  %-18s %6.1f %-6s faixa %.0f–%.0f → %s", e.Nome, e.Valor, e.Unidade, e.Min, e.Max, e.Situacao)
		if e.Desvio > 0 {
			s += fmt.Sprintf(" (desvio de %.1f %s)", e.Desvio, e.Unidade)
		}
		s += "\n"
	}
	s += fmt.Sprintf("Fora da faixa informada: %d de %d\n", r.ForaDaFaixa, len(r.Exames))
	s += "Hábitos da semana:\n"
	for _, h := range r.Habitos {
		s += fmt.Sprintf("  %-22s %d/%d dias · adesão %.1f%% · sequência atual %d\n", h.Nome, h.Feitos, h.Dias, h.Adesao, h.Sequencia)
	}
	s += fmt.Sprintf("Adesão média: %.1f%%\n", r.AdesaoMedia)
	if r.ProximaConsulta != nil {
		s += fmt.Sprintf("Próxima consulta: %s em %s (%s), daqui a %d dias\n",
			r.ProximaConsulta.Especialidade, r.ProximaConsulta.Data, r.ProximaConsulta.Local, r.ProximaConsulta.DiasAte)
	}
	s += "Ressalva: " + Ressalva + "\n"
	return s
}
