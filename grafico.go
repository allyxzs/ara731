package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha, de forma determinística, a nota de cada coluna da demo
// como pepitas sobre a malha da peneira.
func graficoSVG() string {
	rel := relatorioDemo()
	const largura, altura = 820, 460
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="460" fill="#f3e7cf"/>` + "\n")
	// malha da peneira
	for x := 60; x <= 760; x += 28 {
		fmt.Fprintf(&b, `<line x1="%d" y1="110" x2="%d" y2="390" stroke="#b99b62" stroke-width="1"/>`+"\n", x, x)
	}
	for y := 110; y <= 390; y += 28 {
		fmt.Fprintf(&b, `<line x1="60" y1="%d" x2="760" y2="%d" stroke="#b99b62" stroke-width="1"/>`+"\n", y, y)
	}
	b.WriteString(`<rect x="48" y="98" width="724" height="304" fill="none" stroke="#7a4a21" stroke-width="14" rx="18"/>` + "\n")
	fmt.Fprintf(&b, `<text x="410" y="52" text-anchor="middle" font-family="Georgia,serif" font-size="28" fill="#4a2c10">ARA 731 · Qualidade de Dados — nota por coluna</text>`+"\n")
	fmt.Fprintf(&b, `<text x="410" y="82" text-anchor="middle" font-family="Georgia,serif" font-size="16" fill="#7a4a21">demo exemplo/clientes.csv · nota geral %.1f/100 · %d anomalias separadas</text>`+"\n", rel.NotaGeral, rel.TotalAnomalias)
	n := len(rel.Colunas)
	for i, c := range rel.Colunas {
		cx := 60 + (700*(2*i+1))/(2*n)
		// barra = pepita alongada; altura proporcional à nota (máx 230)
		h := int(c.Nota * 2.3)
		y := 390 - h
		cor := "#d9a521"
		if c.Nota < 90 {
			cor = "#c47b2a"
		}
		if c.Nota < 75 {
			cor = "#8d8577"
		}
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="54" height="%d" rx="24" fill="%s" stroke="#7a4a21" stroke-width="2"/>`+"\n", cx-27, y, h, cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="middle" font-family="Georgia,serif" font-size="17" font-weight="bold" fill="#4a2c10">%.1f</text>`+"\n", cx, y-10, c.Nota)
		fmt.Fprintf(&b, `<text x="%d" y="428" text-anchor="middle" font-family="Georgia,serif" font-size="15" fill="#4a2c10">%s</text>`+"\n", cx, escaparXML(c.Nome))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func escaparXML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
