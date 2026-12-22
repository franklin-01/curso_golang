package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

func responder(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(dados); err != nil {
		log.Println("responder:", err)
	}
}

func falhar(w http.ResponseWriter, status int, mensagem string) {
	responder(w, status, map[string]string{"erro": mensagem})
}

func ler(w http.ResponseWriter, r *http.Request, destino any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(destino); err != nil {
		return err
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return errors.New("ha mais de um valor")
	}
	return nil
}

type Contato struct {
	ID    int      `json:"id"`
	Nome  string   `json:"nome"`
	Email string   `json:"email"`
	Fones []string `json:"fones"`
}

// entrada tem os campos que o cliente pode mandar; nil: nao mandou.
type entrada struct {
	Nome  *string   `json:"nome"`
	Email *string   `json:"email"`
	Fones *[]string `json:"fones"`
}

func (e entrada) aplicar(c Contato) Contato {
	if e.Nome != nil {
		c.Nome = strings.TrimSpace(*e.Nome)
	}
	if e.Email != nil {
		c.Email = strings.TrimSpace(*e.Email)
	}
	if e.Fones != nil {
		c.Fones = append([]string{}, *e.Fones...)
	}
	return c
}

func (c Contato) validar() map[string]string {
	campos := make(map[string]string)
	if c.Nome == "" {
		campos["nome"] = "obrigatorio"
	}
	if !strings.Contains(c.Email, "@") {
		campos["email"] = "invalido"
	}
	return campos
}

type servidor struct {
	mu       sync.Mutex
	ultimo   int
	contatos []Contato // protegido por mu
}

// indice precisa ser chamado com mu.
func (s *servidor) indice(r *http.Request) int {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return -1
	}
	return slices.IndexFunc(s.contatos, func(c Contato) bool { return c.ID == id })
}

// conferir valida o contato e responde os erros. Precisa de mu.
func (s *servidor) conferir(w http.ResponseWriter, c Contato) bool {
	if campos := c.validar(); len(campos) > 0 {
		responder(w, http.StatusUnprocessableEntity, map[string]any{"erro": "dados invalidos", "campos": campos})
		return false
	}
	repetido := func(o Contato) bool { return o.ID != c.ID && strings.EqualFold(o.Email, c.Email) }
	if slices.ContainsFunc(s.contatos, repetido) {
		falhar(w, http.StatusConflict, "email ja cadastrado")
		return false
	}
	return true
}

func (s *servidor) listar(w http.ResponseWriter, r *http.Request) {
	busca := strings.ToLower(r.URL.Query().Get("busca"))
	s.mu.Lock()
	defer s.mu.Unlock()
	itens := []Contato{}
	for _, c := range s.contatos {
		if strings.Contains(strings.ToLower(c.Nome), busca) {
			itens = append(itens, c)
		}
	}
	responder(w, http.StatusOK, map[string]any{"itens": itens, "total": len(itens)})
}

func (s *servidor) criar(w http.ResponseWriter, r *http.Request) {
	var e entrada
	if err := ler(w, r, &e); err != nil {
		falhar(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := e.aplicar(Contato{Fones: []string{}})
	if !s.conferir(w, c) {
		return
	}
	s.ultimo++
	c.ID = s.ultimo
	s.contatos = append(s.contatos, c)
	w.Header().Set("Location", "/contatos/"+strconv.Itoa(c.ID))
	responder(w, http.StatusCreated, c)
}

func (s *servidor) ver(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.indice(r)
	if i == -1 {
		falhar(w, http.StatusNotFound, "contato nao encontrado")
		return
	}
	responder(w, http.StatusOK, s.contatos[i])
}

func (s *servidor) mudar(w http.ResponseWriter, r *http.Request) {
	var e entrada
	if err := ler(w, r, &e); err != nil {
		falhar(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.indice(r)
	if i == -1 {
		falhar(w, http.StatusNotFound, "contato nao encontrado")
		return
	}
	c := e.aplicar(s.contatos[i])
	if !s.conferir(w, c) {
		return
	}
	s.contatos[i] = c
	responder(w, http.StatusOK, c)
}

func (s *servidor) apagar(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.indice(r)
	if i == -1 {
		falhar(w, http.StatusNotFound, "contato nao encontrado")
		return
	}
	s.contatos = slices.Delete(s.contatos, i, i+1)
	w.WriteHeader(http.StatusNoContent)
}

func rotas() http.Handler {
	s := &servidor{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /contatos", s.listar)
	mux.HandleFunc("POST /contatos", s.criar)
	mux.HandleFunc("GET /contatos/{id}", s.ver)
	mux.HandleFunc("PATCH /contatos/{id}", s.mudar)
	mux.HandleFunc("DELETE /contatos/{id}", s.apagar)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
