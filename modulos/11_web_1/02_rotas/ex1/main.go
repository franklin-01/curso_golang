package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func somar(w http.ResponseWriter, r *http.Request) {
	a, _ := strconv.Atoi(r.PathValue("a"))
	b, _ := strconv.Atoi(r.PathValue("b"))
	fmt.Fprintln(w, a+b)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /somar/{a}/{b}", somar)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
