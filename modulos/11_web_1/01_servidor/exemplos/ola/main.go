package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type servidor struct {
	visitas atomic.Int64
}

func (s *servidor) inicio(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Bem-vindo! Visitas:", s.visitas.Add(1))
}

func (s *servidor) eco(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Metodo:   ", r.Method)
	fmt.Fprintln(w, "Caminho:  ", r.URL.Path)
	fmt.Fprintln(w, "Navegador:", r.Header.Get("User-Agent"))
}

func (s *servidor) velho(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/eco", http.StatusMovedPermanently)
}

func (s *servidor) rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", s.inicio)
	mux.HandleFunc("/eco", s.eco)
	mux.HandleFunc("/velho", s.velho)
	return mux
}

func main() {
	s := &servidor{}
	fmt.Println("Abra http://localhost:8080 (Ctrl+C encerra)")
	log.Fatal(http.ListenAndServe("localhost:8080", s.rotas()))
}
