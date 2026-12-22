package main

import (
	"fmt"
	"log"
	"net/http"
)

func dados(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `{"curso": "Go"}`)
}

func pedido(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "pedido criado")
}

func antigo(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/dados", http.StatusMovedPermanently)
}

func cofre(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "acesso proibido", http.StatusForbidden)
}

func naoEncontrada(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "pagina nao encontrada", http.StatusNotFound)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/dados", dados)
	mux.HandleFunc("/pedido", pedido)
	mux.HandleFunc("/antigo", antigo)
	mux.HandleFunc("/cofre", cofre)
	mux.HandleFunc("/", naoEncontrada)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
