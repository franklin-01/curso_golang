package main

import (
	"fmt"
	"log"
	"net/http"
)

func inicio(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Ola, web!")
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", inicio)
	return mux
}

func main() {
	fmt.Println("Abra http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
