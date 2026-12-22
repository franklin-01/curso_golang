package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
)

type Livro struct {
	ID     int    `json:"id"`
	Titulo string `json:"titulo"`
}

type servidor struct {
	mu     sync.Mutex
	livros []Livro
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
	responder(w, http.StatusOK, append([]Livro{}, s.livros...))
}

func (s *servidor) criar(w http.ResponseWriter, r *http.Request) {
	var l Livro
	if err := ler(w, r, &l); err != nil {
		falhar(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
		return
	}
	if l.Titulo == "" {
		falhar(w, http.StatusUnprocessableEntity, "titulo obrigatorio")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	l.ID = len(s.livros) + 1
	s.livros = append(s.livros, l)
	w.Header().Set("Location", "/livros/"+strconv.Itoa(l.ID))
	responder(w, http.StatusCreated, l)
}

func (s *servidor) ver(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil || id < 1 || id > len(s.livros) {
		falhar(w, http.StatusNotFound, "livro nao encontrado")
		return
	}
	responder(w, http.StatusOK, s.livros[id-1])
}

func main() {
	s := &servidor{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livros", s.listar)
	mux.HandleFunc("POST /livros", s.criar)
	mux.HandleFunc("GET /livros/{id}", s.ver)
	fmt.Println("API em http://localhost:8080/livros")
	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
