package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Anomalia é um problema concreto encontrado numa célula ou linha.
type Anomalia struct {
	Linha   int    `json:"linha"` // linha no arquivo (cabeçalho = 1)
	Coluna  string `json:"coluna,omitempty"`
	Tipo    string `json:"tipo"` // nulo, duplicata, outlier-iqr, outlier-z, formato, estrutura
	Valor   string `json:"valor,omitempty"`
	Detalhe string `json:"detalhe"`
}

// Coluna resume a qualidade de uma coluna.
type Coluna struct {
	Nome            string  `json:"nome"`
	Tipo            string  `json:"tipo"` // inteiro, decimal, data, email, booleano, texto, misto
	Total           int     `json:"total"`
	Nulos           int     `json:"nulos"`
	Completude      float64 `json:"completude"` // %
	Unicos          int     `json:"unicos"`
	Unicidade       float64 `json:"unicidade"` // % dos não-nulos
	FormatoInvalido int     `json:"formato_invalido"`
	OutliersIQR     int     `json:"outliers_iqr"`
	OutliersZ       int     `json:"outliers_z"`
	Min             float64 `json:"min,omitempty"`
	Max             float64 `json:"max,omitempty"`
	Media           float64 `json:"media,omitempty"`
	Mediana         float64 `json:"mediana,omitempty"`
	Q1              float64 `json:"q1,omitempty"`
	Q3              float64 `json:"q3,omitempty"`
	Nota            float64 `json:"nota"` // 0–100
}

// Relatorio é o resultado completo da análise de um CSV.
type Relatorio struct {
	Linhas           int        `json:"linhas"`
	ColunasN         int        `json:"total_colunas"`
	Delimitador      string     `json:"delimitador"`
	Duplicatas       int        `json:"duplicatas"`
	LinhasDuplicadas []int      `json:"linhas_duplicadas,omitempty"`
	NotaGeral        float64    `json:"nota_geral"`
	TotalAnomalias   int        `json:"total_anomalias"`
	Colunas          []Coluna   `json:"colunas"`
	Anomalias        []Anomalia `json:"anomalias"`
}

var (
	reEmail     = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
	reInteiro   = regexp.MustCompile(`^[+-]?\d+$`)
	layoutsData = []string{"2006-01-02", "02/01/2006", "2006/01/02", "02-01-2006", time.RFC3339, "2006-01-02 15:04:05"}
	nulos       = map[string]bool{"": true, "null": true, "na": true, "n/a": true, "nan": true, "-": true, "?": true, "none": true, "nil": true}
)

func ehNulo(v string) bool { return nulos[strings.ToLower(strings.TrimSpace(v))] }

// parseNumero aceita 1234.56, 1234,56 e 1.234,56 (formato BR).
func parseNumero(v string) (float64, bool) {
	s := strings.TrimSpace(v)
	s = strings.TrimPrefix(s, "R$")
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if strings.Contains(s, ",") && strings.Contains(s, ".") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	} else if strings.Contains(s, ",") {
		s = strings.Replace(s, ",", ".", 1)
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}

func ehData(v string) bool {
	s := strings.TrimSpace(v)
	for _, l := range layoutsData {
		if _, err := time.Parse(l, s); err == nil {
			return true
		}
	}
	return false
}

// pareceData detecta valores com cara de data (para flagrar 2026-02-30).
func pareceData(v string) bool {
	s := strings.TrimSpace(v)
	return regexp.MustCompile(`^\d{4}-\d{2}-\d{2}`).MatchString(s) ||
		regexp.MustCompile(`^\d{2}/\d{2}/\d{4}$`).MatchString(s)
}

func tipoDoValor(v string) string {
	s := strings.TrimSpace(v)
	switch {
	case reEmail.MatchString(s):
		return "email"
	case reInteiro.MatchString(s):
		return "inteiro"
	case ehData(s):
		return "data"
	}
	if _, ok := parseNumero(s); ok && regexp.MustCompile(`^[+-]?[\d.,]+$`).MatchString(s) {
		return "decimal"
	}
	switch strings.ToLower(s) {
	case "true", "false", "sim", "não", "nao", "yes", "no":
		return "booleano"
	}
	return "texto"
}

func arredonda1(f float64) float64 { return math.Round(f*10) / 10 }

// quantil com interpolação linear (método usual de planilhas).
func quantil(ordenados []float64, q float64) float64 {
	if len(ordenados) == 0 {
		return 0
	}
	pos := q * float64(len(ordenados)-1)
	baixo := int(math.Floor(pos))
	alto := int(math.Ceil(pos))
	if baixo == alto {
		return ordenados[baixo]
	}
	return ordenados[baixo] + (ordenados[alto]-ordenados[baixo])*(pos-float64(baixo))
}

// AnalisarCSV lê um CSV (vírgula ou ponto-e-vírgula, detectado) e devolve o relatório.
func AnalisarCSV(r io.Reader) (*Relatorio, error) {
	bruto, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	texto := strings.TrimPrefix(string(bruto), "\ufeff")
	if strings.TrimSpace(texto) == "" {
		return nil, fmt.Errorf("arquivo vazio: nenhum dado para peneirar")
	}
	delim := ','
	primeira := texto
	if i := strings.IndexByte(texto, '\n'); i >= 0 {
		primeira = texto[:i]
	}
	if strings.Count(primeira, ";") > strings.Count(primeira, ",") {
		delim = ';'
	}
	leitor := csv.NewReader(strings.NewReader(texto))
	leitor.Comma = delim
	leitor.FieldsPerRecord = -1
	leitor.TrimLeadingSpace = true
	registros, err := leitor.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV inválido: %w", err)
	}
	if len(registros) < 1 {
		return nil, fmt.Errorf("CSV sem cabeçalho")
	}
	cabecalho := registros[0]
	for i := range cabecalho {
		cabecalho[i] = strings.TrimSpace(cabecalho[i])
		if cabecalho[i] == "" {
			cabecalho[i] = fmt.Sprintf("coluna_%d", i+1)
		}
	}
	linhas := registros[1:]
	// Remove linhas totalmente vazias do fim (artefato de quebra final).
	for len(linhas) > 0 && linhaVazia(linhas[len(linhas)-1]) {
		linhas = linhas[:len(linhas)-1]
	}

	rel := &Relatorio{ColunasN: len(cabecalho), Linhas: len(linhas), Delimitador: string(delim)}
	var anomalias []Anomalia

	// Duplicatas de linha inteira (normalizada).
	vistas := map[string]int{}
	for i, linha := range linhas {
		chave := strings.Join(normalizarLinha(linha, len(cabecalho)), "\x1f")
		if primeira, ok := vistas[chave]; ok {
			rel.Duplicatas++
			rel.LinhasDuplicadas = append(rel.LinhasDuplicadas, i+2)
			anomalias = append(anomalias, Anomalia{Linha: i + 2, Tipo: "duplicata",
				Detalhe: fmt.Sprintf("linha idêntica à linha %d", primeira)})
		} else {
			vistas[chave] = i + 2
		}
		if len(linha) != len(cabecalho) {
			anomalias = append(anomalias, Anomalia{Linha: i + 2, Tipo: "estrutura",
				Detalhe: fmt.Sprintf("linha com %d campos; cabeçalho tem %d", len(linha), len(cabecalho))})
		}
	}

	somaNotas := 0.0
	for c, nome := range cabecalho {
		col, anoms := analisarColuna(nome, c, linhas)
		rel.Colunas = append(rel.Colunas, col)
		anomalias = append(anomalias, anoms...)
		somaNotas += col.Nota
	}
	if len(cabecalho) > 0 {
		rel.NotaGeral = somaNotas / float64(len(cabecalho))
	}
	if rel.Linhas > 0 && rel.Duplicatas > 0 {
		penalidade := math.Min(10, float64(rel.Duplicatas)/float64(rel.Linhas)*100*0.5)
		rel.NotaGeral -= penalidade
	}
	rel.NotaGeral = arredonda1(clamp(rel.NotaGeral, 0, 100))

	sort.SliceStable(anomalias, func(i, j int) bool {
		if anomalias[i].Linha != anomalias[j].Linha {
			return anomalias[i].Linha < anomalias[j].Linha
		}
		return anomalias[i].Coluna < anomalias[j].Coluna
	})
	if anomalias == nil {
		anomalias = []Anomalia{}
	}
	rel.Anomalias = anomalias
	rel.TotalAnomalias = len(anomalias)
	return rel, nil
}

func linhaVazia(l []string) bool {
	for _, v := range l {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

func normalizarLinha(l []string, n int) []string {
	out := make([]string, n)
	for i := 0; i < n && i < len(l); i++ {
		out[i] = strings.TrimSpace(l[i])
	}
	return out
}

func clamp(f, lo, hi float64) float64 { return math.Min(hi, math.Max(lo, f)) }

func analisarColuna(nome string, idx int, linhas [][]string) (Coluna, []Anomalia) {
	col := Coluna{Nome: nome, Total: len(linhas)}
	var anomalias []Anomalia
	contagemTipo := map[string]int{}
	unicos := map[string]bool{}
	type celula struct {
		linha int
		valor string
	}
	var naoNulos []celula
	for i, linha := range linhas {
		v := ""
		if idx < len(linha) {
			v = strings.TrimSpace(linha[idx])
		}
		if ehNulo(v) {
			col.Nulos++
			anomalias = append(anomalias, Anomalia{Linha: i + 2, Coluna: nome, Tipo: "nulo",
				Detalhe: "valor ausente"})
			continue
		}
		naoNulos = append(naoNulos, celula{i + 2, v})
		unicos[strings.ToLower(v)] = true
		contagemTipo[tipoDoValor(v)]++
	}
	col.Unicos = len(unicos)
	if col.Total > 0 {
		col.Completude = arredonda1(float64(col.Total-col.Nulos) / float64(col.Total) * 100)
	}
	if len(naoNulos) > 0 {
		col.Unicidade = arredonda1(float64(col.Unicos) / float64(len(naoNulos)) * 100)
	}

	// Tipo dominante (inteiro+decimal contam juntos como numérico p/ decisão,
	// mas o rótulo preserva inteiro quando todos são inteiros).
	col.Tipo = tipoDominante(contagemTipo, len(naoNulos))

	// Anomalias de formato: valor fora do tipo dominante forte (>=70%),
	// ou com cara de e-mail/data mas inválido.
	forte := len(naoNulos) > 0 && float64(contagemTipo[col.Tipo])/float64(len(naoNulos)) >= 0.7
	if col.Tipo == "decimal" { // inteiros também são decimais válidos
		forte = len(naoNulos) > 0 &&
			float64(contagemTipo["decimal"]+contagemTipo["inteiro"])/float64(len(naoNulos)) >= 0.7
	}
	for _, cel := range naoNulos {
		t := tipoDoValor(cel.valor)
		invalido := false
		motivo := ""
		switch {
		case strings.Contains(cel.valor, "@") && t != "email":
			invalido, motivo = true, "parece e-mail, mas o formato é inválido"
		case pareceData(cel.valor) && t != "data":
			invalido, motivo = true, "parece data, mas não é uma data válida"
		case forte && col.Tipo != "texto" && col.Tipo != "misto" && !compativel(col.Tipo, t):
			invalido, motivo = true, fmt.Sprintf("esperado %s, encontrado %s", col.Tipo, t)
		}
		if invalido {
			col.FormatoInvalido++
			anomalias = append(anomalias, Anomalia{Linha: cel.linha, Coluna: nome,
				Tipo: "formato", Valor: cel.valor, Detalhe: motivo})
		}
	}

	// Estatísticas e outliers para colunas numéricas.
	if col.Tipo == "inteiro" || col.Tipo == "decimal" {
		var valores []float64
		var linhasNum []int
		var textosNum []string
		for _, cel := range naoNulos {
			if f, ok := parseNumero(cel.valor); ok && tipoDoValor(cel.valor) != "texto" {
				valores = append(valores, f)
				linhasNum = append(linhasNum, cel.linha)
				textosNum = append(textosNum, cel.valor)
			}
		}
		if len(valores) > 0 {
			ordenados := append([]float64(nil), valores...)
			sort.Float64s(ordenados)
			col.Min, col.Max = ordenados[0], ordenados[len(ordenados)-1]
			soma := 0.0
			for _, v := range valores {
				soma += v
			}
			col.Media = arredonda1(soma / float64(len(valores)))
			col.Mediana = arredonda1(quantil(ordenados, 0.5))
			col.Q1 = arredonda1(quantil(ordenados, 0.25))
			col.Q3 = arredonda1(quantil(ordenados, 0.75))
			iqr := col.Q3 - col.Q1
			limInf, limSup := col.Q1-1.5*iqr, col.Q3+1.5*iqr
			// z-score
			media := soma / float64(len(valores))
			variancia := 0.0
			for _, v := range valores {
				variancia += (v - media) * (v - media)
			}
			desvio := math.Sqrt(variancia / float64(len(valores)))
			for i, v := range valores {
				if iqr > 0 && (v < limInf || v > limSup) {
					col.OutliersIQR++
					anomalias = append(anomalias, Anomalia{Linha: linhasNum[i], Coluna: nome,
						Tipo: "outlier-iqr", Valor: textosNum[i],
						Detalhe: fmt.Sprintf("fora do intervalo IQR [%.2f, %.2f]", limInf, limSup)})
				}
				if desvio > 0 && math.Abs(v-media)/desvio > 3 {
					col.OutliersZ++
					anomalias = append(anomalias, Anomalia{Linha: linhasNum[i], Coluna: nome,
						Tipo: "outlier-z", Valor: textosNum[i],
						Detalhe: fmt.Sprintf("z-score %.2f (média %.2f, desvio %.2f)", (v-media)/desvio, media, desvio)})
				}
			}
		}
	}

	// Nota: penaliza nulos, formato inválido e outliers (IQR).
	nota := 100.0
	if col.Total > 0 {
		nota -= (100 - col.Completude) * 0.5
		nota -= float64(col.FormatoInvalido) / float64(col.Total) * 100 * 0.7
		nota -= math.Min(20, float64(col.OutliersIQR)/float64(col.Total)*100*0.5)
	}
	col.Nota = arredonda1(clamp(nota, 0, 100))
	return col, anomalias
}

func compativel(dominante, t string) bool {
	if dominante == t {
		return true
	}
	return dominante == "decimal" && t == "inteiro"
}

func tipoDominante(contagem map[string]int, total int) string {
	if total == 0 {
		return "texto"
	}
	// Numérico combinado
	numericos := contagem["inteiro"] + contagem["decimal"]
	melhor, melhorN := "texto", 0
	for t, n := range contagem {
		if n > melhorN {
			melhor, melhorN = t, n
		}
	}
	if numericos > melhorN {
		if contagem["decimal"] == 0 {
			return "inteiro"
		}
		return "decimal"
	}
	if float64(melhorN)/float64(total) < 0.6 && melhor != "texto" {
		return "misto"
	}
	return melhor
}
