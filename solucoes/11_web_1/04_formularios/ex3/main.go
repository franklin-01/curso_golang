package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

var pagina = template.Must(template.New("").Parse(`<!DOCTYPE html>
<html lang="pt-br">
<head>
  <meta charset="utf-8"><title>Compras</title>
  <style>.feito { text-decoration: line-through; } form { display: inline; }</style>
</head>
<body>
  <h1>Compras</h1>
  {{if .Itens}}
  <ul>
    {{range .Itens}}
    <li{{if .Feito}} class="feito"{{end}}>{{.Nome}}
      <form method="post" action="/itens/{{.ID}}/feito"><button>feito</button></form>
      <form method="post" action="/itens/{{.ID}}/apagar"><button>apagar</button></form>
    </li>
    {{end}}
  </ul>
  {{else}}
  <p>Lista vazia.</p>
  {{end}}
  <form method="post" action="/itens">
    <input name="nome" value="{{.Nome}}"> <button>Incluir</button>
  </form>
  {{with .Erro}}<p class="erro">{{.}}</p>{{end}}
</body>
</html>
`))

type Item struct {
	ID    int
	Nome  string
	Feito bool
}

type servidor struct {
	mu      sync.Mutex
	proximo int
	itens   []Item // protegido por mu
}

type dados struct {
	Itens []Item
	Nome  string
	Erro  string
}

func (s *servidor) mostrar(w http.ResponseWriter, status int, d dados) {
	s.mu.Lock()
	d.Itens = slices.Clone(s.itens)
	s.mu.Unlock()
	var buf bytes.Buffer
	if err := pagina.Execute(&buf, d); err != nil {
		log.Println("template:", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (s *servidor) inicio(w http.ResponseWriter, r *http.Request) {
	s.mostrar(w, http.StatusOK, dados{})
}

// incluir devolve a mensagem de erro, ou "".
func (s *servidor) incluir(nome string) string {
	if nome == "" {
		return "informe o nome"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.ContainsFunc(s.itens, func(i Item) bool { return strings.EqualFold(i.Nome, nome) }) {
		return "item repetido"
	}
	s.proximo++
	s.itens = append(s.itens, Item{ID: s.proximo, Nome: nome})
	return ""
}

func (s *servidor) criar(w http.ResponseWriter, r *http.Request) {
	nome := strings.TrimSpace(r.PostFormValue("nome"))
	if erro := s.incluir(nome); erro != "" {
		s.mostrar(w, http.StatusUnprocessableEntity, dados{Nome: nome, Erro: erro})
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// mudar cria um handler que acha o item do endereco e chama f com mu.
func (s *servidor) mudar(f func(i int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id")) // invalido vira 0
		s.mu.Lock()
		defer s.mu.Unlock()
		i := slices.IndexFunc(s.itens, func(i Item) bool { return i.ID == id })
		if i == -1 {
			http.NotFound(w, r)
			return
		}
		f(i)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func rotas() http.Handler {
	s := &servidor{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.inicio)
	mux.HandleFunc("POST /itens", s.criar)
	mux.HandleFunc("POST /itens/{id}/feito", s.mudar(func(i int) { s.itens[i].Feito = !s.itens[i].Feito }))
	mux.HandleFunc("POST /itens/{id}/apagar", s.mudar(func(i int) { s.itens = slices.Delete(s.itens, i, i+1) }))
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
