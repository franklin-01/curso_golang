package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// numero le um pedaco do caminho. Se ele for invalido, ja responde.
func numero(w http.ResponseWriter, r *http.Request, nome string) (int, bool) {
	texto := r.PathValue(nome)
	n, err := strconv.Atoi(texto)
	if err != nil {
		http.Error(w, "numero invalido: "+texto, http.StatusBadRequest)
		return 0, false
	}
	return n, true
}

func doisNumeros(w http.ResponseWriter, r *http.Request) (a, b int, ok bool) {
	if a, ok = numero(w, r, "a"); !ok {
		return 0, 0, false
	}
	b, ok = numero(w, r, "b")
	return a, b, ok
}

func somar(w http.ResponseWriter, r *http.Request) {
	a, b, ok := doisNumeros(w, r)
	if !ok {
		return
	}
	fmt.Fprintln(w, a+b)
}

func dividir(w http.ResponseWriter, r *http.Request) {
	a, b, ok := doisNumeros(w, r)
	if !ok {
		return
	}
	if b == 0 {
		http.Error(w, "divisao por zero", http.StatusBadRequest)
		return
	}
	fmt.Fprintln(w, a/b)
}

func repetir(w http.ResponseWriter, r *http.Request) {
	n, ok := numero(w, r, "n")
	if !ok {
		return
	}
	if n < 1 || n > 100 {
		http.Error(w, "n deve ir de 1 a 100", http.StatusBadRequest)
		return
	}
	fmt.Fprintln(w, strings.Repeat(r.PathValue("texto"), n))
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /somar/{a}/{b}", somar)
	mux.HandleFunc("GET /dividir/{a}/{b}", dividir)
	mux.HandleFunc("GET /repetir/{texto}/{n}", repetir)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
