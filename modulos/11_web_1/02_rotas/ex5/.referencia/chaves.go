// Package chaves guarda textos por chave e os serve por HTTP.
package chaves

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const limite = 1000

// item continua no map depois de apagado, para a versao nao voltar.
type item struct {
	texto  string
	versao int
	existe bool
}

type servidor struct {
	mu    sync.Mutex
	itens map[string]*item // protegido por mu
}

// Novo cria um servidor vazio.
func Novo() http.Handler {
	s := &servidor{itens: make(map[string]*item)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /chaves", s.listar)
	mux.HandleFunc("GET /chaves/{chave...}", s.ler)
	mux.HandleFunc("PUT /chaves/{chave...}", s.gravar)
	mux.HandleFunc("DELETE /chaves/{chave...}", s.apagar)
	return mux
}

func etag(versao int) string { return strconv.Quote(strconv.Itoa(versao)) }

// pegar precisa ser chamado com mu. Uma chave ausente vira um item que
// nao existe.
func (s *servidor) pegar(r *http.Request) *item {
	if i, ok := s.itens[r.PathValue("chave")]; ok {
		return i
	}
	return &item{}
}

// conferir responde 412 se o cliente pediu outra versao.
func conferir(w http.ResponseWriter, r *http.Request, i *item) bool {
	m := r.Header.Get("If-Match")
	if m != "" && (!i.existe || m != etag(i.versao)) {
		http.Error(w, "a versao mudou", http.StatusPreconditionFailed)
		return false
	}
	return true
}

func (s *servidor) listar(w http.ResponseWriter, r *http.Request) {
	prefixo := r.URL.Query().Get("prefixo")
	s.mu.Lock()
	defer s.mu.Unlock()
	var lista []string
	for chave, i := range s.itens {
		if i.existe && strings.HasPrefix(chave, prefixo) {
			lista = append(lista, chave)
		}
	}
	slices.Sort(lista)
	for _, chave := range lista {
		fmt.Fprintln(w, chave)
	}
}

func (s *servidor) ler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.pegar(r)
	if !i.existe {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("ETag", etag(i.versao))
	if r.Header.Get("If-None-Match") == etag(i.versao) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, i.texto)
}

func (s *servidor) gravar(w http.ResponseWriter, r *http.Request) {
	chave := r.PathValue("chave")
	if chave == "" {
		http.Error(w, "chave vazia", http.StatusBadRequest)
		return
	}
	texto, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limite))
	var grande *http.MaxBytesError
	if errors.As(err, &grande) {
		http.Error(w, "texto grande demais", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		http.Error(w, "corpo invalido", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.pegar(r)
	if !conferir(w, r, i) {
		return
	}
	existia := i.existe
	i.texto, i.existe = string(texto), true
	i.versao++
	s.itens[chave] = i
	w.Header().Set("ETag", etag(i.versao))
	if !existia {
		w.WriteHeader(http.StatusCreated)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *servidor) apagar(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.pegar(r)
	if !conferir(w, r, i) {
		return
	}
	if !i.existe {
		http.NotFound(w, r)
		return
	}
	i.existe, i.texto = false, ""
	w.WriteHeader(http.StatusNoContent)
}
