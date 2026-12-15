package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const versao = "1.0.0"

const ajuda = `ARA 731 — Qualidade de Dados
Peneira de garimpo: pepitas (dados bons) de um lado, cascalho (anomalias) do outro.
Tudo local e privado: nenhum dado sai da sua máquina.

Uso:
  ara731 demo                    peneira o CSV de exemplo (determinístico)
  ara731 analisar <arquivo.csv>  analisa um CSV seu (vírgula ou ponto-e-vírgula)
  ara731 analisar <arq> --json   mesmo relatório em JSON
  ara731 grafico [arquivo]       gera o SVG de notas por coluna da demo
                                 (padrão: assets/grafico.svg)
  ara731 serve [porta]           peneira web em http://127.0.0.1:7310 (só local)
  ara731 --version               mostra a versão
  ara731 --help                  esta ajuda

O que a peneira separa: nulos, duplicatas de linha, outliers (IQR e z-score),
anomalias de formato (e-mail/data/número), completude, unicidade e uma
nota de qualidade de 0 a 100 por coluna e geral.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v", "version":
		fmt.Printf("ARA 731 Qualidade de Dados %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "analisar", "analise", "analyze":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "erro: informe o arquivo CSV. Ex.: ./bin/ara731 analisar exemplo/clientes.csv")
			os.Exit(2)
		}
		jsonSaida := false
		for _, a := range args[2:] {
			if a == "--json" {
				jsonSaida = true
			}
		}
		if err := comandoAnalisar(args[1], jsonSaida, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := 7310
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		io.WriteString(os.Stderr, ajuda)
		os.Exit(2)
	}
}

func comandoAnalisar(caminho string, jsonSaida bool, w io.Writer) error {
	f, err := os.Open(caminho)
	if err != nil {
		return err
	}
	defer f.Close()
	rel, err := AnalisarCSV(f)
	if err != nil {
		return err
	}
	if jsonSaida {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(rel)
	}
	fmt.Fprint(w, formatarRelatorio(rel, caminho))
	return nil
}

func formatarRelatorio(rel *Relatorio, origem string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🪣 ARA 731 — Qualidade de Dados · %s\n", origem)
	fmt.Fprintf(&b, "%d linhas × %d colunas (delimitador %q) · duplicatas: %d · anomalias: %d\n",
		rel.Linhas, rel.ColunasN, rel.Delimitador, rel.Duplicatas, rel.TotalAnomalias)
	fmt.Fprintf(&b, "NOTA GERAL: %.1f/100\n\n", rel.NotaGeral)
	fmt.Fprintf(&b, "%-16s %-9s %6s %6s %6s %7s %7s %6s\n",
		"coluna", "tipo", "nulos", "compl%", "únic%", "form✗", "outIQR", "nota")
	for _, c := range rel.Colunas {
		fmt.Fprintf(&b, "%-16s %-9s %6d %6.1f %6.1f %7d %7d %6.1f\n",
			c.Nome, c.Tipo, c.Nulos, c.Completude, c.Unicidade, c.FormatoInvalido, c.OutliersIQR, c.Nota)
		if c.Tipo == "inteiro" || c.Tipo == "decimal" {
			fmt.Fprintf(&b, "%-16s min %.2f · mediana %.2f · média %.2f · máx %.2f · Q1 %.2f · Q3 %.2f · outliers z %d\n",
				"", c.Min, c.Mediana, c.Media, c.Max, c.Q1, c.Q3, c.OutliersZ)
		}
	}
	if len(rel.Anomalias) > 0 {
		b.WriteString("\nCascalho separado (anomalias):\n")
		for _, a := range rel.Anomalias {
			loc := fmt.Sprintf("linha %d", a.Linha)
			if a.Coluna != "" {
				loc += " · " + a.Coluna
			}
			val := ""
			if a.Valor != "" {
				val = fmt.Sprintf(" %q", a.Valor)
			}
			fmt.Fprintf(&b, "  [%s] %s%s — %s\n", a.Tipo, loc, val, a.Detalhe)
		}
	} else {
		b.WriteString("\nNenhum cascalho: só pepitas. ✨\n")
	}
	return b.String()
}
