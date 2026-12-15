// ARA 521 — Saúde Pessoal: prontuário local de exames, hábitos e consultas.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
)

const Versao = "1.0.0"

func uso() {
	fmt.Print(`ARA 521 — Saúde Pessoal (local e privado)
Uso:
  ara521 demo                     demonstração determinística offline
  ara521 analisar arquivo.json [AAAA-MM-DD]
                                  resume um prontuário JSON (exemplo/prontuario.json)
  ara521 imc <pesoKg> <alturaM>   calcula o IMC (referência populacional)
  ara521 grafico [arquivo.svg]    gera o gráfico SVG (padrão: stdout)
  ara521 serve                    interface web em http://127.0.0.1:5210
  ara521 --version | --help
Ressalva: não substitui médico, não diagnostica e não prescreve.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara521", Versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		fmt.Print(RodarDemo())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "imc":
		if len(args) != 3 {
			falhar(fmt.Errorf("uso: ara521 imc <pesoKg> <alturaM>"))
		}
		peso, err1 := strconv.ParseFloat(args[1], 64)
		altura, err2 := strconv.ParseFloat(args[2], 64)
		if err1 != nil || err2 != nil {
			falhar(fmt.Errorf("peso e altura precisam ser números (ex.: 72.5 1.72)"))
		}
		imc, err := IMC(peso, altura)
		if err != nil {
			falhar(err)
		}
		fmt.Printf("IMC %.1f · faixa %s (referência populacional, não diagnóstico)\n", imc, FaixaIMC(imc))
	case "analisar":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara521 analisar arquivo.json [AAAA-MM-DD]"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		p, err := LerProntuario(dados)
		if err != nil {
			falhar(err)
		}
		ref := DataDemo
		if len(args) > 2 {
			ref = args[2]
		}
		resumo, err := Analisar(p, ref)
		if err != nil {
			falhar(err)
		}
		saida, _ := json.MarshalIndent(resumo, "", "  ")
		fmt.Println(string(saida))
	case "serve":
		endereco := fmt.Sprintf("127.0.0.1:%d", Porta)
		fmt.Println("ARA 521 em http://" + endereco + " (só localhost; Ctrl+C para parar)")
		if err := http.ListenAndServe(endereco, NovoServidor()); err != nil {
			falhar(err)
		}
	default:
		uso()
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
