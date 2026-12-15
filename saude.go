// ARA 521 — Saúde Pessoal. Núcleo local e determinístico: organiza exames,
// hábitos e consultas informados pela própria pessoa. Não diagnostica, não
// prescreve e não substitui médico — apenas compara valores com a faixa de
// referência que veio no arquivo e faz contas de organização.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"time"
)

type Exame struct {
	Nome    string  `json:"nome"`
	Valor   float64 `json:"valor"`
	Unidade string  `json:"unidade"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Data    string  `json:"data"`
}

type Consulta struct {
	Especialidade string `json:"especialidade"`
	Data          string `json:"data"`
	Local         string `json:"local"`
}

type Habito struct {
	Nome      string `json:"nome"`
	Meta      string `json:"meta"`
	Registros []bool `json:"registros"` // um por dia, na ordem
}

type Prontuario struct {
	Paciente  string     `json:"paciente"`
	PesoKg    float64    `json:"pesoKg"`
	AlturaM   float64    `json:"alturaM"`
	Exames    []Exame    `json:"exames"`
	Consultas []Consulta `json:"consultas"`
	Habitos   []Habito   `json:"habitos"`
}

type ExameAvaliado struct {
	Exame
	Situacao string  `json:"situacao"` // abaixo | dentro | acima (da faixa informada)
	Desvio   float64 `json:"desvio"`   // distância até a faixa, na unidade do exame
	Posicao  float64 `json:"posicao"`  // 0..1 dentro da faixa (limitado)
}

type HabitoResumo struct {
	Nome      string  `json:"nome"`
	Meta      string  `json:"meta"`
	Feitos    int     `json:"feitos"`
	Dias      int     `json:"dias"`
	Adesao    float64 `json:"adesao"` // percentual 0..100
	Sequencia int     `json:"sequenciaAtual"`
}

type ConsultaResumo struct {
	Consulta
	DiasAte int `json:"diasAte"`
}

type Resumo struct {
	Paciente        string          `json:"paciente"`
	IMC             float64         `json:"imc"`
	IMCFaixa        string          `json:"imcFaixa"`
	Exames          []ExameAvaliado `json:"exames"`
	ForaDaFaixa     int             `json:"foraDaFaixa"`
	Habitos         []HabitoResumo  `json:"habitos"`
	AdesaoMedia     float64         `json:"adesaoMedia"`
	ProximaConsulta *ConsultaResumo `json:"proximaConsulta,omitempty"`
	Ressalva        string          `json:"ressalva"`
}

const Ressalva = "Organização pessoal apenas: não substitui médico, não diagnostica e não prescreve. Leve exames fora da faixa ao profissional que acompanha você."

// IMC devolve peso/altura² arredondado a 1 casa.
func IMC(pesoKg, alturaM float64) (float64, error) {
	if pesoKg <= 0 || alturaM <= 0 {
		return 0, fmt.Errorf("peso e altura precisam ser positivos")
	}
	return math.Round(pesoKg/(alturaM*alturaM)*10) / 10, nil
}

// FaixaIMC nomeia a faixa estatística usual do IMC (referência populacional,
// não diagnóstico individual).
func FaixaIMC(imc float64) string {
	switch {
	case imc < 18.5:
		return "abaixo de 18,5"
	case imc < 25:
		return "18,5 a 24,9"
	case imc < 30:
		return "25 a 29,9"
	default:
		return "30 ou mais"
	}
}

func AvaliarExame(e Exame) ExameAvaliado {
	a := ExameAvaliado{Exame: e}
	largura := e.Max - e.Min
	switch {
	case e.Valor < e.Min:
		a.Situacao, a.Desvio, a.Posicao = "abaixo", round1(e.Min-e.Valor), 0
	case e.Valor > e.Max:
		a.Situacao, a.Desvio, a.Posicao = "acima", round1(e.Valor-e.Max), 1
	default:
		a.Situacao = "dentro"
		if largura > 0 {
			a.Posicao = round3((e.Valor - e.Min) / largura)
		} else {
			a.Posicao = 0.5
		}
	}
	return a
}

func ResumirHabito(h Habito) HabitoResumo {
	feitos := 0
	for _, r := range h.Registros {
		if r {
			feitos++
		}
	}
	seq := 0
	for i := len(h.Registros) - 1; i >= 0 && h.Registros[i]; i-- {
		seq++
	}
	adesao := 0.0
	if len(h.Registros) > 0 {
		adesao = round1(float64(feitos) / float64(len(h.Registros)) * 100)
	}
	return HabitoResumo{Nome: h.Nome, Meta: h.Meta, Feitos: feitos, Dias: len(h.Registros), Adesao: adesao, Sequencia: seq}
}

// Analisar resume o prontuário em relação à data de referência (AAAA-MM-DD).
func Analisar(p Prontuario, referencia string) (Resumo, error) {
	ref, err := time.Parse("2006-01-02", referencia)
	if err != nil {
		return Resumo{}, fmt.Errorf("data de referência inválida %q (use AAAA-MM-DD)", referencia)
	}
	imc, err := IMC(p.PesoKg, p.AlturaM)
	if err != nil {
		return Resumo{}, err
	}
	r := Resumo{Paciente: p.Paciente, IMC: imc, IMCFaixa: FaixaIMC(imc), Ressalva: Ressalva}
	for _, e := range p.Exames {
		a := AvaliarExame(e)
		if a.Situacao != "dentro" {
			r.ForaDaFaixa++
		}
		r.Exames = append(r.Exames, a)
	}
	soma := 0.0
	for _, h := range p.Habitos {
		hr := ResumirHabito(h)
		soma += hr.Adesao
		r.Habitos = append(r.Habitos, hr)
	}
	if len(r.Habitos) > 0 {
		r.AdesaoMedia = round1(soma / float64(len(r.Habitos)))
	}
	consultas := append([]Consulta(nil), p.Consultas...)
	sort.Slice(consultas, func(i, j int) bool { return consultas[i].Data < consultas[j].Data })
	for _, c := range consultas {
		d, err := time.Parse("2006-01-02", c.Data)
		if err != nil {
			return Resumo{}, fmt.Errorf("data de consulta inválida %q", c.Data)
		}
		dias := int(d.Sub(ref).Hours() / 24)
		if dias >= 0 {
			r.ProximaConsulta = &ConsultaResumo{Consulta: c, DiasAte: dias}
			break
		}
	}
	return r, nil
}

func LerProntuario(dados []byte) (Prontuario, error) {
	var p Prontuario
	if err := json.Unmarshal(dados, &p); err != nil {
		return p, fmt.Errorf("JSON inválido: %w", err)
	}
	return p, nil
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
