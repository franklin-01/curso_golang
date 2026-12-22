package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
)

type servidor struct {
	frases []string
	vez    atomic.Int64
}

func carregar(arquivo string) ([]string, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, err
	}
	var frases []string
	for linha := range strings.Lines(string(dados)) {
		if linha = strings.TrimSpace(linha); linha != "" {
			frases = append(frases, linha)
		}
	}
	if len(frases) == 0 {
		return nil, fmt.Errorf("%s nao tem frases", arquivo)
	}
	return frases, nil
}

func (s *servidor) frase(w http.ResponseWriter, r *http.Request) {
	i := (s.vez.Add(1) - 1) % int64(len(s.frases))
	fmt.Fprintln(w, s.frases[i])
}

func (s *servidor) total(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, len(s.frases))
}

func (s *servidor) rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/frase", s.frase)
	mux.HandleFunc("/total", s.total)
	return mux
}

func executar(porta int, arquivo string) error {
	frases, err := carregar(arquivo)
	if err != nil {
		return err
	}
	s := &servidor{frases: frases}
	endereco := fmt.Sprintf("localhost:%d", porta)
	fmt.Printf("Servindo %d frase(s) em http://%s\n", len(frases), endereco)
	return http.ListenAndServe(endereco, s.rotas())
}

func main() {
	porta := flag.Int("porta", 8080, "porta do servidor")
	arquivo := flag.String("arquivo", "frases.txt", "arquivo com uma frase por linha")
	flag.Parse()
	if err := executar(*porta, *arquivo); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
