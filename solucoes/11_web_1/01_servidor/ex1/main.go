package main

import (
	"fmt"
	"log"
	"net/http"
)

func inicio(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Ola, web!")
}

func sobre(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Feito em Go")
}

func soma(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "%d + %d = %d\n", 2, 2, 2+2)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", inicio)
	mux.HandleFunc("/sobre", sobre)
	mux.HandleFunc("/soma", soma)
	return mux
}

func main() {
	fmt.Println("Abra http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
