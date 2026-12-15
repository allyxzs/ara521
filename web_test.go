package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(NovoServidor())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["ok"] != true || health["agente"] != "ara521" {
		t.Fatalf("health: %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("demo: %v %v", resp, err)
	}
	var resumo Resumo
	json.NewDecoder(resp.Body).Decode(&resumo)
	if resumo.IMC != 24.5 || resumo.ForaDaFaixa != 2 {
		t.Fatalf("resumo demo: %+v", resumo)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("página: %v %v", resp, err)
	}
	corpo := make([]byte, 200000)
	n, _ := resp.Body.Read(corpo)
	pagina := string(corpo[:n])
	for _, trecho := range []string{"Prontuário pessoal", "EXAMES", "carimbo"} {
		if !strings.Contains(pagina, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}

func TestAPIImc(t *testing.T) {
	srv := httptest.NewServer(NovoServidor())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/imc", "application/json", strings.NewReader(`{"pesoKg":72.5,"alturaM":1.72}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("imc: %v %v", resp, err)
	}
	var r map[string]any
	json.NewDecoder(resp.Body).Decode(&r)
	if r["imc"] != 24.5 {
		t.Fatalf("imc: %v", r)
	}
}
