package main

import (
	"encoding/json"
	"net/http"
)

const Porta = 5210

func NovoServidor() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(PaginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara521", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		resumo, _ := Analisar(ProntuarioDemo(), DataDemo)
		escreverJSON(w, resumo)
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Prontuario Prontuario `json:"prontuario"`
			Referencia string     `json:"referencia"`
		}
		if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido"})
			return
		}
		if corpo.Referencia == "" {
			corpo.Referencia = DataDemo
		}
		resumo, err := Analisar(corpo.Prontuario, corpo.Referencia)
		if err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
			return
		}
		escreverJSON(w, resumo)
	})
	mux.HandleFunc("/api/imc", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			PesoKg  float64 `json:"pesoKg"`
			AlturaM float64 `json:"alturaM"`
		}
		if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido"})
			return
		}
		imc, err := IMC(corpo.PesoKg, corpo.AlturaM)
		if err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
			return
		}
		escreverJSON(w, map[string]any{"imc": imc, "faixa": FaixaIMC(imc), "ressalva": Ressalva})
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) { escreverJSONStatus(w, http.StatusOK, v) }

func escreverJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
