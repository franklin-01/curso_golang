package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

const limite = 1000

// lerTexto le o corpo. Se houver um problema, ja responde.
func lerTexto(w http.ResponseWriter, r *http.Request) (string, bool) {
	dados, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limite))
	var grande *http.MaxBytesError
	switch {
	case errors.As(err, &grande):
		http.Error(w, "texto grande demais", http.StatusRequestEntityTooLarge)
		return "", false
	case err != nil:
		http.Error(w, "nao foi possivel ler o texto", http.StatusBadRequest)
		return "", false
	case len(dados) == 0:
		http.Error(w, "texto vazio", http.StatusBadRequest)
		return "", false
	}
	return string(dados), true
}

func contar(w http.ResponseWriter, r *http.Request) {
	texto, ok := lerTexto(w, r)
	if !ok {
		return
	}
	linhas := 0
	leitor := bufio.NewScanner(strings.NewReader(texto))
	for leitor.Scan() {
		linhas++
	}
	fmt.Fprintf(w, "linhas: %d\npalavras: %d\n", linhas, len(strings.Fields(texto)))
}

func maiusculas(w http.ResponseWriter, r *http.Request) {
	texto, ok := lerTexto(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, strings.ToUpper(texto))
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /contar", contar)
	mux.HandleFunc("POST /maiusculas", maiusculas)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
