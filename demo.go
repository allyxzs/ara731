package main

import (
	_ "embed"
	"strings"
)

//go:embed exemplo/clientes.csv
var csvExemplo string

// relatorioDemo analisa o CSV de exemplo embutido (anomalias plantadas).
func relatorioDemo() *Relatorio {
	rel, err := AnalisarCSV(strings.NewReader(csvExemplo))
	if err != nil {
		panic(err) // exemplo embutido é fixo e testado
	}
	return rel
}

func rodarDemo() string {
	rel := relatorioDemo()
	var b strings.Builder
	b.WriteString("Demo determinística e offline — exemplo/clientes.csv\n")
	b.WriteString("(25 clientes fictícios com anomalias plantadas: nulos, e-mail\n")
	b.WriteString("sem @, idade \"trinta\" e 999, valor \"abc\" e 98750, data 30 de\n")
	b.WriteString("fevereiro e uma linha duplicada.)\n\n")
	b.WriteString(formatarRelatorio(rel, "exemplo/clientes.csv"))
	return b.String()
}
