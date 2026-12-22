package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

type link struct {
	endereco string
	usos     int
}

type servidor struct {
	gerar func() string

	mu      sync.Mutex
	links   map[string]*link  // por codigo; protegido por mu
	codigos map[string]string // por endereco; protegido por mu
}

func novoServidor(gerar func() string) *servidor {
	return &servidor{gerar: gerar, links: make(map[string]*link), codigos: make(map[string]string)}
}

func lerEndereco(r io.Reader) (string, error) {
	dados, err := io.ReadAll(io.LimitReader(r, 2000))
	if err != nil {
		return "", err
	}
	texto := strings.TrimSpace(string(dados))
	u, err := url.Parse(texto)
	if err != nil {
		return "", err
	}
	if u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return "", errors.New("falta http:// ou a maquina")
	}
	return texto, nil
}

// encurtar devolve o codigo e se ele e novo.
func (s *servidor) encurtar(endereco string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if codigo, ok := s.codigos[endereco]; ok {
		return codigo, false
	}
	codigo := s.gerar()
	for s.links[codigo] != nil || codigo == "links" {
		codigo = s.gerar()
	}
	s.links[codigo] = &link{endereco: endereco}
	s.codigos[endereco] = codigo
	return codigo, true
}

func (s *servidor) criar(w http.ResponseWriter, r *http.Request) {
	endereco, err := lerEndereco(r.Body)
	if err != nil {
		http.Error(w, "endereco invalido", http.StatusBadRequest)
		return
	}
	codigo, novo := s.encurtar(endereco)
	w.Header().Set("Location", "/"+codigo)
	if novo {
		w.WriteHeader(http.StatusCreated)
	}
	fmt.Fprintln(w, codigo)
}

func (s *servidor) seguir(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[r.PathValue("codigo")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	l.usos++
	http.Redirect(w, r, l.endereco, http.StatusFound)
}

func (s *servidor) ver(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[r.PathValue("codigo")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintln(w, l.endereco, l.usos)
}

func (s *servidor) apagar(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	codigo := r.PathValue("codigo")
	l, ok := s.links[codigo]
	if !ok {
		http.NotFound(w, r)
		return
	}
	delete(s.links, codigo)
	delete(s.codigos, l.endereco)
	w.WriteHeader(http.StatusNoContent)
}

func (s *servidor) rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /links", s.criar)
	mux.HandleFunc("GET /{codigo}", s.seguir)
	mux.HandleFunc("GET /links/{codigo}", s.ver)
	mux.HandleFunc("DELETE /links/{codigo}", s.apagar)
	return mux
}

func aoAcaso() string {
	const letras = "abcdefghijkmnpqrstuvwxyz23456789"
	codigo := make([]byte, 6)
	for i := range codigo {
		codigo[i] = letras[rand.IntN(len(letras))]
	}
	return string(codigo)
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", novoServidor(aoAcaso).rotas()))
}
