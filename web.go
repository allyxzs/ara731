package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"status": "ok", "agente": "ara731", "versao": versao})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, relatorioDemo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST com o CSV no corpo", http.StatusMethodNotAllowed)
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		if err != nil {
			http.Error(w, "erro lendo corpo", http.StatusBadRequest)
			return
		}
		texto := string(corpo)
		if strings.HasPrefix(strings.TrimSpace(texto), "{") {
			var pedido struct {
				CSV string `json:"csv"`
			}
			if err := json.Unmarshal(corpo, &pedido); err == nil && pedido.CSV != "" {
				texto = pedido.CSV
			}
		}
		rel, err := AnalisarCSV(strings.NewReader(texto))
		if err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, rel)
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 731 — peneira de garimpo em http://%s (só local, Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
