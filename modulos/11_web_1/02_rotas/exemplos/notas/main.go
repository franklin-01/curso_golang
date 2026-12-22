package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type servidor struct {
	mu      sync.Mutex
	proximo int
	notas   map[int]string
}

func (s *servidor) criar(w http.ResponseWriter, r *http.Request) {
	texto, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1000))
	if err != nil || len(texto) == 0 {
		http.Error(w, "mande um texto de ate 1000 bytes", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.proximo++
	s.notas[s.proximo] = string(texto)
	w.Header().Set("Location", fmt.Sprintf("/notas/%d", s.proximo))
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, s.proximo)
}

func (s *servidor) listar(w http.ResponseWriter, r *http.Request) {
	busca := r.URL.Query().Get("busca")
	s.mu.Lock()
	defer s.mu.Unlock()
	var ids []int
	for id, texto := range s.notas {
		if strings.Contains(texto, busca) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		fmt.Fprintf(w, "%d: %s\n", id, s.notas[id])
	}
}

func (s *servidor) apagar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "id invalido", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.notas[id]; !ok {
		http.Error(w, "nota nao encontrada", http.StatusNotFound)
		return
	}
	delete(s.notas, id)
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	s := &servidor{notas: make(map[int]string)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notas", s.listar)
	mux.HandleFunc("POST /notas", s.criar)
	mux.HandleFunc("DELETE /notas/{id}", s.apagar)
	fmt.Println(`Experimente:
  curl -i -d 'comprar pao' http://localhost:8080/notas
  curl 'http://localhost:8080/notas?busca=pao'
  curl -i -X DELETE http://localhost:8080/notas/1`)
	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
