package main

import (
	"strings"
	"testing"
)

func analisar(t *testing.T, csv string) *Relatorio {
	t.Helper()
	rel, err := AnalisarCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	return rel
}

func coluna(rel *Relatorio, nome string) Coluna {
	for _, c := range rel.Colunas {
		if c.Nome == nome {
			return c
		}
	}
	return Coluna{}
}

func TestDemoValores(t *testing.T) {
	rel := relatorioDemo()
	if rel.Linhas != 25 || rel.ColunasN != 7 {
		t.Fatalf("linhas/colunas = %d/%d, esperado 25/7", rel.Linhas, rel.ColunasN)
	}
	if rel.Duplicatas != 1 || len(rel.LinhasDuplicadas) != 1 || rel.LinhasDuplicadas[0] != 25 {
		t.Fatalf("duplicatas = %d %v", rel.Duplicatas, rel.LinhasDuplicadas)
	}
	if c := coluna(rel, "email"); c.Tipo != "email" || c.Nulos != 1 || c.FormatoInvalido != 1 {
		t.Fatalf("email = %+v", c)
	}
	if c := coluna(rel, "idade"); c.Tipo != "inteiro" || c.Nulos != 1 || c.FormatoInvalido != 1 || c.OutliersIQR != 1 {
		t.Fatalf("idade = %+v", c)
	}
	if c := coluna(rel, "valor_compra"); c.Tipo != "decimal" || c.FormatoInvalido != 1 || c.OutliersIQR != 1 || c.OutliersZ != 1 {
		t.Fatalf("valor_compra = %+v", c)
	}
	if c := coluna(rel, "data_cadastro"); c.Tipo != "data" || c.FormatoInvalido != 1 {
		t.Fatalf("data_cadastro = %+v", c)
	}
	if rel.NotaGeral <= 0 || rel.NotaGeral >= 100 {
		t.Fatalf("nota geral implausível: %v", rel.NotaGeral)
	}
	if !strings.Contains(rodarDemo(), "NOTA GERAL") {
		t.Fatal("demo sem nota geral")
	}
}

func TestTiposECompletude(t *testing.T) {
	rel := analisar(t, "a,b,c\n1,2026-01-01,x@y.com\n2,2026-01-02,\n3,,z@y.com\n")
	if coluna(rel, "a").Tipo != "inteiro" || coluna(rel, "b").Tipo != "data" || coluna(rel, "c").Tipo != "email" {
		t.Fatalf("tipos: %+v", rel.Colunas)
	}
	if c := coluna(rel, "c"); c.Nulos != 1 || c.Completude != 66.7 || c.Unicidade != 100 {
		t.Fatalf("c = %+v", c)
	}
}

func TestPontoEVirgulaENumeroBR(t *testing.T) {
	rel := analisar(t, "produto;preco\narroz;1.234,56\nfeijao;7,90\n")
	if rel.Delimitador != ";" {
		t.Fatalf("delimitador %q", rel.Delimitador)
	}
	c := coluna(rel, "preco")
	if c.Tipo != "decimal" || c.Max != 1234.56 {
		t.Fatalf("preco = %+v", c)
	}
}

func TestOutliersIQREZ(t *testing.T) {
	var b strings.Builder
	b.WriteString("x\n")
	for i := 0; i < 20; i++ {
		b.WriteString("10\n")
	}
	// variação mínima para IQR > 0
	rel := analisar(t, "x\n8\n9\n10\n11\n12\n9\n10\n11\n8\n12\n10\n9\n11\n10\n500\n")
	c := coluna(rel, "x")
	if c.OutliersIQR != 1 || c.OutliersZ != 1 || c.Mediana != 10 {
		t.Fatalf("x = %+v", c)
	}
	_ = b
}

func TestDuplicatasEEstrutura(t *testing.T) {
	rel := analisar(t, "a,b\n1,2\n1,2\n3\n")
	if rel.Duplicatas != 1 {
		t.Fatalf("duplicatas %d", rel.Duplicatas)
	}
	achou := false
	for _, a := range rel.Anomalias {
		if a.Tipo == "estrutura" {
			achou = true
		}
	}
	if !achou {
		t.Fatal("sem anomalia de estrutura")
	}
}

func TestNotaColunaPerfeita(t *testing.T) {
	rel := analisar(t, "a,b\n1,x\n2,y\n3,z\n")
	if rel.NotaGeral != 100 || rel.TotalAnomalias != 0 {
		t.Fatalf("rel = %+v", rel)
	}
}

func TestVazioEErros(t *testing.T) {
	if _, err := AnalisarCSV(strings.NewReader("  \n")); err == nil {
		t.Fatal("esperava erro para vazio")
	}
	if _, err := AnalisarCSV(strings.NewReader("a,b\n\"sem fechar,2\n")); err == nil {
		t.Fatal("esperava erro para aspas abertas")
	}
}

func TestNulosTextuais(t *testing.T) {
	rel := analisar(t, "a\nNULL\nn/a\n-\n5\n")
	if c := coluna(rel, "a"); c.Nulos != 3 || c.Tipo != "inteiro" {
		t.Fatalf("a = %+v", c)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico não determinístico")
	}
	if !strings.Contains(graficoSVG(), "valor_compra") {
		t.Fatal("grafico sem coluna da demo")
	}
}
