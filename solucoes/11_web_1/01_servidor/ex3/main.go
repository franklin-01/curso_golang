package main

import (
	"fmt"
	"log"
	"net/http"
	"slices"
	"sync"
)

type servidor struct {
	mu      sync.Mutex
	visitas map[string]int // protegido por mu
}

func novoServidor() *servidor {
	return &servidor{visitas: make(map[string]int)}
}

// contar soma uma visita e devolve o novo total.
func (s *servidor) contar(caminho string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.visitas[caminho]++
	return s.visitas[caminho]
}

// linhas devolve o relatorio, em ordem.
func (s *servidor) linhas() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var linhas []string
	for caminho, n := range s.visitas {
		linhas = append(linhas, fmt.Sprintf("%s: %d", caminho, n))
	}
	slices.Sort(linhas)
	return linhas
}

func (s *servidor) visitar(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "%s: %d\n", r.URL.Path, s.contar(r.URL.Path))
}

func (s *servidor) relatorio(w http.ResponseWriter, r *http.Request) {
	linhas := s.linhas()
	if len(linhas) == 0 {
		fmt.Fprintln(w, "nenhuma visita")
	}
	for _, linha := range linhas {
		fmt.Fprintln(w, linha)
	}
}

func (s *servidor) rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/visitas/", s.visitar)
	mux.HandleFunc("/relatorio", s.relatorio)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", novoServidor().rotas()))
}
