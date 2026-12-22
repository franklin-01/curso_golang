package main

import (
	"encoding/json"
	"log"
	"maps"
	"net/http"
	"slices"
	"sync"
)

type Moeda struct {
	Sigla    string `json:"sigla"`
	Centavos int    `json:"centavos"`
}

type servidor struct {
	mu     sync.Mutex
	moedas map[string]int // protegido por mu
}

func responder(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(dados); err != nil {
		log.Println("responder:", err)
	}
}

func falhar(w http.ResponseWriter, status int, mensagem string) {
	responder(w, status, map[string]string{"erro": mensagem})
}

func (s *servidor) listar(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lista := []Moeda{}
	for _, sigla := range slices.Sorted(maps.Keys(s.moedas)) {
		lista = append(lista, Moeda{sigla, s.moedas[sigla]})
	}
	responder(w, http.StatusOK, lista)
}

func rotas() http.Handler {
	s := &servidor{moedas: map[string]int{"USD": 545, "EUR": 630}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /moedas", s.listar)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
