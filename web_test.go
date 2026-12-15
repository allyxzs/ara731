package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	r, err := http.Get(srv.URL + "/api/health")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("health: %v %v", r, err)
	}
	var h map[string]any
	json.NewDecoder(r.Body).Decode(&h)
	if h["status"] != "ok" || h["agente"] != "ara731" {
		t.Fatalf("health = %v", h)
	}
	r, err = http.Get(srv.URL + "/api/demo")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("demo: %v", err)
	}
	var rel Relatorio
	json.NewDecoder(r.Body).Decode(&rel)
	if rel.Linhas != 25 || rel.Duplicatas != 1 {
		t.Fatalf("demo rel = %+v", rel)
	}
	r, err = http.Get(srv.URL + "/")
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("raiz: %v", err)
	}
}

func TestAnalisarPOST(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	r, err := http.Post(srv.URL+"/api/analisar", "text/csv",
		strings.NewReader("email,idade\na@b.com,30\na@b,999\n"))
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("post: %v %v", r, err)
	}
	var rel Relatorio
	json.NewDecoder(r.Body).Decode(&rel)
	if coluna(&rel, "email").FormatoInvalido != 1 {
		t.Fatalf("rel = %+v", rel.Colunas)
	}
	// JSON {"csv": ...}
	r, err = http.Post(srv.URL+"/api/analisar", "application/json",
		strings.NewReader(`{"csv":"a\n1\n2\n"}`))
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("post json: %v %v", r, err)
	}
	// vazio -> 400
	r, err = http.Post(srv.URL+"/api/analisar", "text/csv", strings.NewReader(""))
	if err != nil || r.StatusCode != 400 {
		t.Fatalf("post vazio deveria ser 400: %v", r.StatusCode)
	}
}
