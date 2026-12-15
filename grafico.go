package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha, de forma determinística, a posição de cada exame da
// demo dentro da faixa informada e a adesão dos hábitos.
func GraficoSVG() string {
	r, _ := Analisar(ProntuarioDemo(), DataDemo)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Exames e hábitos da demo do ARA 521">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#f7f1de"/>` + "\n")
	b.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#274156">ARA 521 — Saúde Pessoal</text>` + "\n")
	b.WriteString(`<text x="40" y="74" font-family="Georgia,serif" font-size="14" fill="#5a6b7a">Posição de cada exame na faixa informada · dados fictícios da demo</text>` + "\n")
	y := 116
	for _, e := range r.Exames {
		cor := "#2e7d5b"
		if e.Situacao != "dentro" {
			cor = "#b03a2e"
		}
		x := 300 + int(e.Posicao*420)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#274156">%s</text>`+"\n", y+5, e.Nome)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="420" height="14" rx="7" fill="#dfe8d8"/>`+"\n", y-7)
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="10" fill="%s"/>`+"\n", x, y, cor)
		fmt.Fprintf(&b, `<text x="735" y="%d" font-family="Georgia,serif" font-size="13" fill="%s">%s</text>`+"\n", y+5, cor, e.Situacao)
		y += 44
	}
	y += 14
	fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="17" fill="#274156">Adesão aos hábitos (semana da demo)</text>`+"\n", y)
	y += 18
	for _, h := range r.Habitos {
		largura := int(h.Adesao / 100 * 420)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#274156">%s</text>`+"\n", y+14, h.Nome)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="420" height="16" rx="4" fill="#e7ddc4"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%d" height="16" rx="4" fill="#38618c"/>`+"\n", y, largura)
		fmt.Fprintf(&b, `<text x="735" y="%d" font-family="Georgia,serif" font-size="13" fill="#274156">%.1f%%</text>`+"\n", y+14, h.Adesao)
		y += 34
	}
	b.WriteString(`<text x="40" y="440" font-family="Georgia,serif" font-size="12" fill="#8a7a5c">Não substitui médico. Gráfico gerado pelo próprio ARA 521 (comando grafico).</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
