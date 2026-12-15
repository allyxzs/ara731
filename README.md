# ARA 731 — Qualidade de Dados

![Demo do ARA 731: a peneira de garimpo sacudindo pepitas e cascalho](assets/demo.gif)

<p align="center"><img src="assets/logo.svg" width="96" alt="Logo do ARA 731: peneira de garimpo com pepitas douradas e cascalho"></p>

> **Peneira de garimpo: pepitas de um lado, cascalho do outro.**
> Anomalias de dados encontradas cedo — antes de virarem relatório errado,
> modelo torto ou decisão ruim. Tudo **local e privado**: nenhum dado sai
> da sua máquina, sem nuvem, sem dependências externas (só a stdlib do Go).

O ARA 731 lê um CSV, infere o tipo de cada coluna e separa o cascalho:
**nulos, duplicatas de linha, outliers (IQR e z-score), anomalias de formato
(e-mail, data, número), linhas quebradas** — e dá uma **nota de qualidade
de 0 a 100** por coluna e geral, com completude e unicidade.

![Print da interface: peneira com uma pepita por coluna e o caderno do garimpeiro](assets/print.png)

## O que ele faz

- **Parser CSV de verdade** (`encoding/csv`): detecta delimitador vírgula ou
  ponto-e-vírgula, aceita BOM, aspas e números no formato brasileiro
  (`1.234,56`, `7,90`, `R$ 42,00`).
- **Inferência de tipo por coluna**: inteiro, decimal, data (`2026-01-05`,
  `05/01/2026`, RFC 3339…), e-mail, booleano, texto ou misto — pelo tipo
  dominante dos valores não-nulos.
- **Nulos** reconhecidos: vazio, `NULL`, `n/a`, `NaN`, `-`, `?` e afins.
- **Duplicatas** de linha inteira, com o número das linhas repetidas.
- **Outliers** em colunas numéricas por dois métodos: intervalo IQR
  (Q1 − 1,5·IQR … Q3 + 1,5·IQR) e z-score (|z| > 3), com mínimo, mediana,
  média, máximo, Q1 e Q3 por coluna.
- **Anomalias de formato**: e-mail sem `@` ou com domínio inválido, data com
  cara de data mas inexistente (`2026-02-30`), texto onde a coluna é
  numérica (`idade = "trinta"`), e linhas com número errado de campos.
- **Completude** (% preenchido), **unicidade** (% de valores distintos) e
  **nota 0–100**: a nota da coluna penaliza nulos, formato inválido e
  outliers IQR; a nota geral é a média das colunas menos a penalidade por
  duplicatas.

## Exemplo real (a demo)

A demo peneira [`exemplo/clientes.csv`](exemplo/clientes.csv): 25 clientes
fictícios com anomalias plantadas. Saída real de `./bin/ara731 demo`:

```text
25 linhas × 7 colunas (delimitador ",") · duplicatas: 1 · anomalias: 11
NOTA GERAL: 95.3/100

coluna           tipo       nulos compl%  únic%   form✗  outIQR   nota
id               inteiro        0  100.0   96.0       0       0  100.0
nome             texto          0  100.0   96.0       0       0  100.0
email            email          1   96.0   95.8       1       0   95.2
idade            inteiro        1   96.0   91.7       1       1   93.2
                 min 24.00 · mediana 34.00 · média 76.80 · máx 999.00 · Q1 29.00 · Q3 40.50 · outliers z 1
valor_compra     decimal        0  100.0   96.0       1       1   95.2
                 min 89.90 · mediana 255.00 · média 4373.30 · máx 98750.00 · Q1 171.20 · Q3 371.50 · outliers z 1
data_cadastro    data           0  100.0   96.0       1       0   97.2
estado           texto          0  100.0   44.0       0       0  100.0
```

O cascalho separado (11 anomalias), cada uma com linha e motivo:

```text
[outlier-iqr] linha 18 · idade "999" — fora do intervalo IQR [11.75, 57.75]
[outlier-z]   linha 18 · idade "999" — z-score 4.69
[formato]     linha 19 · email "sara-sem-arroba.exemplo.com" — esperado email
[nulo]        linha 20 · email — valor ausente
[formato]     linha 21 · idade "trinta" — esperado inteiro
[formato]     linha 22 · valor_compra "abc" — esperado decimal
[formato]     linha 23 · data_cadastro "2026-02-30" — não é uma data válida
[nulo]        linha 24 · idade — valor ausente
[duplicata]   linha 25 — linha idêntica à linha 3
[outlier-iqr] linha 26 · valor_compra "98750.00" — fora do intervalo IQR [-129.25, 671.95]
[outlier-z]   linha 26 · valor_compra "98750.00" — z-score 4.80
```

![Gráfico gerado pelo próprio ARA 731: nota de cada coluna como pepita na malha](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só para compilar; o lançador compila na primeira chamada).

```bash
./bin/ara731 demo                          # peneira o exemplo (determinístico, offline)
./bin/ara731 analisar exemplo/clientes.csv # analisa um CSV seu
./bin/ara731 analisar seu-arquivo.csv --json
./bin/ara731 grafico assets/grafico.svg    # SVG de notas da demo (byte a byte determinístico)
./bin/ara731 serve                         # interface web em http://127.0.0.1:7310
./bin/ara731 --version
./bin/ara731 --help
```

Ou via `make`: `make test`, `make demo`, `make grafico`, `make serve`,
`make assets`, `make check`.

## Interface web — a peneira

`./bin/ara731 serve` sobe **só em `127.0.0.1:7310`**. A página é uma peneira
de garimpo à beira do rio: aro de madeira, malha, uma **pepita dourada por
coluna** (tamanho = nota; clique para ver completude/unicidade), **pedrinhas
cinzas** para as anomalias e o **caderno do garimpeiro** ao lado com a nota
geral, a tabela por coluna e a lista do cascalho. Dá para sacudir a peneira,
colar um CSV ou escolher um arquivo para analisar na hora.

## API JSON (local)

| Rota | Descrição |
|---|---|
| `GET /` | interface da peneira |
| `GET /api/health` | `{"status":"ok","agente":"ara731","versao":"1.0.0"}` |
| `GET /api/demo` | relatório completo da demo |
| `POST /api/analisar` | corpo = CSV cru (`text/csv`) ou `{"csv":"..."}`; devolve o relatório |

O relatório traz `linhas`, `total_colunas`, `delimitador`, `duplicatas`,
`nota_geral`, `total_anomalias`, `colunas[]` (tipo, nulos, completude,
unicidade, formato inválido, outliers IQR/z, estatísticas, nota) e
`anomalias[]` (linha, coluna, tipo, valor, detalhe).

```bash
curl -s http://127.0.0.1:7310/api/health
curl -s -X POST --data-binary @exemplo/clientes.csv http://127.0.0.1:7310/api/analisar
```

## Testes

```bash
go vet ./...
go test ./... -count=1
```

11 testes cobrindo o núcleo (tipos, completude/unicidade, ponto-e-vírgula e
número BR, outliers IQR/z, duplicatas, estrutura, nulos textuais, erros,
valores exatos da demo, gráfico determinístico) e o servidor
(health, demo, `POST /api/analisar` em CSV e JSON, erro 400 para vazio).
O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda testes, demo, análise
do exemplo e confere o `grafico.svg` byte a byte.

## Privacidade

Ferramenta local e determinística: sem rede externa, sem CDN, sem telemetria,
sem IA na nuvem. O CSV que você analisa é processado na sua máquina e não é
gravado em disco pelo agente. O servidor escuta apenas em `127.0.0.1`.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).

---

Família ARA · 7xx Engenharia & Qualidade · agente 731.
