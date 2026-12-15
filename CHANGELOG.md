# Changelog

## 1.0.0 — 2026-12-15

- Lançamento inicial do ARA 731 — Qualidade de Dados (família 7xx Engenharia & Qualidade).
- Parser CSV (vírgula ou ponto-e-vírgula detectado, números BR `1.234,56`) só com a stdlib do Go.
- Inferência de tipo por coluna (inteiro, decimal, data, e-mail, booleano, texto, misto).
- Anomalias: nulos, duplicatas de linha, outliers IQR e z-score, formato inválido
  (e-mail/data/número), linhas com número errado de campos.
- Completude, unicidade e nota de qualidade 0–100 por coluna e geral.
- CLI: `demo`, `analisar <arquivo.csv> [--json]`, `grafico`, `serve`, `--version`/`--help`.
- Interface web local (peneira de garimpo) em `127.0.0.1:7310` com API JSON
  (`/api/health`, `/api/demo`, `POST /api/analisar`).
