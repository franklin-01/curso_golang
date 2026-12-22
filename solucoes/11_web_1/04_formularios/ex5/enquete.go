// Package enquete e um site de enquetes, guardadas em um arquivo JSON.
package enquete

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

//go:embed paginas
var arquivos embed.FS

var paginas = template.Must(template.ParseFS(arquivos, "paginas/*.html"))

var (
	errNaoExiste = errors.New("enquete nao existe")
	errOpcao     = errors.New("opcao invalida")
)

// Opcao de uma enquete.
type Opcao struct {
	Texto string `json:"texto"`
	Votos int    `json:"votos"`
}

// Enquete e uma pergunta com opcoes. O ID e a posicao no arquivo.
type Enquete struct {
	ID       int     `json:"id"`
	Pergunta string  `json:"pergunta"`
	Opcoes   []Opcao `json:"opcoes"`
}

// Porcento diz quanto os votos representam do total.
func (e Enquete) Porcento(votos int) int {
	total := 0
	for _, o := range e.Opcoes {
		total += o.Votos
	}
	if total == 0 {
		return 0
	}
	return (votos*100 + total/2) / total
}

func (e Enquete) clonar() Enquete {
	e.Opcoes = slices.Clone(e.Opcoes)
	return e
}

type armazem struct {
	arquivo string

	mu       sync.Mutex
	enquetes []Enquete // protegido por mu
}

func abrir(arquivo string) (*armazem, error) {
	a := &armazem{arquivo: arquivo}
	dados, err := os.ReadFile(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(dados, &a.enquetes); err != nil {
		return nil, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	return a, nil
}

// salvar precisa ser chamado com mu.
func (a *armazem) salvar() error {
	dados, err := json.MarshalIndent(a.enquetes, "", "  ")
	if err != nil {
		return err
	}
	temporario := a.arquivo + ".tmp"
	if err := os.WriteFile(temporario, dados, 0o600); err != nil {
		return err
	}
	return os.Rename(temporario, a.arquivo)
}

func (a *armazem) criar(pergunta string, opcoes []string) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	e := Enquete{ID: len(a.enquetes) + 1, Pergunta: pergunta}
	for _, texto := range opcoes {
		e.Opcoes = append(e.Opcoes, Opcao{Texto: texto})
	}
	a.enquetes = append(a.enquetes, e)
	return e.ID, a.salvar()
}

// indice precisa ser chamado com mu.
func (a *armazem) indice(id int) (int, error) {
	if id < 1 || id > len(a.enquetes) {
		return 0, errNaoExiste
	}
	return id - 1, nil
}

func (a *armazem) ver(id int) (Enquete, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	i, err := a.indice(id)
	if err != nil {
		return Enquete{}, err
	}
	return a.enquetes[i].clonar(), nil
}

func (a *armazem) votar(id int, opcao string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	i, err := a.indice(id)
	if err != nil {
		return err
	}
	opcoes := a.enquetes[i].Opcoes
	o := slices.IndexFunc(opcoes, func(o Opcao) bool { return o.Texto == opcao })
	if o == -1 {
		return errOpcao
	}
	opcoes[o].Votos++
	return a.salvar()
}

// listar devolve as enquetes, das mais novas para as mais antigas.
func (a *armazem) listar() []Enquete {
	a.mu.Lock()
	defer a.mu.Unlock()
	lista := make([]Enquete, 0, len(a.enquetes))
	for _, e := range slices.Backward(a.enquetes) {
		lista = append(lista, e.clonar())
	}
	return lista
}

type servidor struct {
	armazem *armazem
}

// Novo cria o site com as enquetes do arquivo.
func Novo(arquivo string) (http.Handler, error) {
	a, err := abrir(arquivo)
	if err != nil {
		return nil, err
	}
	s := &servidor{armazem: a}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.inicio)
	mux.HandleFunc("GET /nova", s.nova)
	mux.HandleFunc("POST /enquetes", s.criar)
	mux.HandleFunc("GET /enquetes/{id}", s.ver)
	mux.HandleFunc("POST /enquetes/{id}/votos", s.votar)
	return mux, nil
}

func mostrar(w http.ResponseWriter, status int, nome string, dados any) {
	var buf bytes.Buffer
	if err := paginas.ExecuteTemplate(&buf, nome, dados); err != nil {
		falhar(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func falhar(w http.ResponseWriter, err error) {
	log.Println("enquete:", err)
	http.Error(w, "erro interno", http.StatusInternalServerError)
}

func (s *servidor) inicio(w http.ResponseWriter, r *http.Request) {
	mostrar(w, http.StatusOK, "inicio.html", s.armazem.listar())
}

type formulario struct {
	Pergunta, Opcoes, Erro string
}

func (s *servidor) nova(w http.ResponseWriter, r *http.Request) {
	mostrar(w, http.StatusOK, "nova.html", formulario{})
}

func lerOpcoes(texto string) ([]string, error) {
	var opcoes []string
	for linha := range strings.Lines(texto) {
		linha = strings.TrimSpace(linha)
		if linha == "" {
			continue
		}
		if slices.Contains(opcoes, linha) {
			return nil, errors.New("opcoes repetidas")
		}
		opcoes = append(opcoes, linha)
	}
	if len(opcoes) < 2 || len(opcoes) > 5 {
		return nil, errors.New("informe de 2 a 5 opcoes")
	}
	return opcoes, nil
}

func (s *servidor) criar(w http.ResponseWriter, r *http.Request) {
	f := formulario{Pergunta: strings.TrimSpace(r.PostFormValue("pergunta")), Opcoes: r.PostFormValue("opcoes")}
	opcoes, err := lerOpcoes(f.Opcoes)
	if f.Pergunta == "" {
		err = errors.New("informe a pergunta")
	}
	if err != nil {
		f.Erro = err.Error()
		mostrar(w, http.StatusUnprocessableEntity, "nova.html", f)
		return
	}
	id, err := s.armazem.criar(f.Pergunta, opcoes)
	if err != nil {
		falhar(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/enquetes/%d", id), http.StatusSeeOther)
}

type paginaVer struct {
	Enquete
	Erro string
}

func (s *servidor) mostrarEnquete(w http.ResponseWriter, r *http.Request, status int, erro string) {
	id, _ := strconv.Atoi(r.PathValue("id")) // invalido vira 0
	e, err := s.armazem.ver(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	mostrar(w, status, "ver.html", paginaVer{Enquete: e, Erro: erro})
}

func (s *servidor) ver(w http.ResponseWriter, r *http.Request) {
	s.mostrarEnquete(w, r, http.StatusOK, "")
}

func (s *servidor) votar(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	err := s.armazem.votar(id, r.PostFormValue("opcao"))
	switch {
	case errors.Is(err, errNaoExiste):
		http.NotFound(w, r)
	case errors.Is(err, errOpcao):
		s.mostrarEnquete(w, r, http.StatusUnprocessableEntity, err.Error())
	case err != nil:
		falhar(w, err)
	default:
		http.Redirect(w, r, fmt.Sprintf("/enquetes/%d", id), http.StatusSeeOther)
	}
}
