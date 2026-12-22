package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

//go:embed pagina.html
var texto string

var pagina = template.Must(template.New("").Parse(texto))

type Convidado struct {
	Nome    string
	Pessoas int
}

type Formulario struct {
	Nome, Pessoas string // como foram digitados
	Erros         map[string]string
}

func (f *Formulario) validar() Convidado {
	f.Erros = make(map[string]string)
	if f.Nome == "" {
		f.Erros["nome"] = "informe o nome"
	}
	n, err := strconv.Atoi(f.Pessoas)
	if err != nil || n < 1 || n > 10 {
		f.Erros["pessoas"] = "informe de 1 a 10"
	}
	return Convidado{Nome: f.Nome, Pessoas: n}
}

type servidor struct {
	mu    sync.Mutex
	lista []Convidado
}

func (s *servidor) mostrar(w http.ResponseWriter, status int, f Formulario) {
	s.mu.Lock()
	lista := slices.Clone(s.lista)
	s.mu.Unlock()
	var buf bytes.Buffer
	if err := pagina.Execute(&buf, map[string]any{"Lista": lista, "Form": f}); err != nil {
		log.Println(err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (s *servidor) ver(w http.ResponseWriter, r *http.Request) {
	s.mostrar(w, http.StatusOK, Formulario{Pessoas: "1"})
}

func (s *servidor) criar(w http.ResponseWriter, r *http.Request) {
	f := Formulario{Nome: strings.TrimSpace(r.PostFormValue("nome")), Pessoas: r.PostFormValue("pessoas")}
	c := f.validar()
	if len(f.Erros) > 0 {
		s.mostrar(w, http.StatusUnprocessableEntity, f)
		return
	}
	s.mu.Lock()
	s.lista = append(s.lista, c)
	s.mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	s := &servidor{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.ver)
	mux.HandleFunc("POST /convidados", s.criar)
	fmt.Println("Abra http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", mux))
}
