package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"maps"
	"net/http"
	"slices"
	"strings"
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

func ler(w http.ResponseWriter, r *http.Request, destino any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(destino); err != nil {
		return err
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return errors.New("ha mais de um valor")
	}
	return nil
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

func (s *servidor) ver(w http.ResponseWriter, r *http.Request) {
	sigla := strings.ToUpper(r.PathValue("sigla"))
	s.mu.Lock()
	defer s.mu.Unlock()
	centavos, ok := s.moedas[sigla]
	if !ok {
		falhar(w, http.StatusNotFound, "moeda nao encontrada")
		return
	}
	responder(w, http.StatusOK, Moeda{sigla, centavos})
}

func (s *servidor) gravar(w http.ResponseWriter, r *http.Request) {
	var dados struct {
		Centavos int `json:"centavos"`
	}
	if err := ler(w, r, &dados); err != nil {
		falhar(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
		return
	}
	if dados.Centavos <= 0 {
		falhar(w, http.StatusUnprocessableEntity, "centavos precisa ser maior que zero")
		return
	}
	sigla := strings.ToUpper(r.PathValue("sigla"))
	s.mu.Lock()
	defer s.mu.Unlock()
	status := http.StatusOK
	if _, ok := s.moedas[sigla]; !ok {
		status = http.StatusCreated
	}
	s.moedas[sigla] = dados.Centavos
	responder(w, status, Moeda{sigla, dados.Centavos})
}

func rotas() http.Handler {
	s := &servidor{moedas: map[string]int{"USD": 545, "EUR": 630}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /moedas", s.listar)
	mux.HandleFunc("GET /moedas/{sigla}", s.ver)
	mux.HandleFunc("PUT /moedas/{sigla}", s.gravar)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
