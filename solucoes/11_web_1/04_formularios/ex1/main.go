package main

import (
	"html/template"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
)

var pagina = template.Must(template.New("").Parse(`<!DOCTYPE html>
<html lang="pt-br">
<head><meta charset="utf-8"><title>Presenca</title></head>
<body>
  <ul>{{range .Nomes}}<li>{{.}}</li>{{end}}</ul>
  {{with .Erro}}<p class="erro">{{.}}</p>{{end}}
  <form method="post" action="/assinar">
    <input name="nome"> <button>Assinar</button>
  </form>
</body>
</html>
`))

type servidor struct {
	mu    sync.Mutex
	nomes []string
}

func (s *servidor) mostrar(w http.ResponseWriter, status int, erro string) {
	s.mu.Lock()
	nomes := slices.Clone(s.nomes)
	s.mu.Unlock()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	pagina.Execute(w, map[string]any{"Nomes": nomes, "Erro": erro})
}

func (s *servidor) inicio(w http.ResponseWriter, r *http.Request) {
	s.mostrar(w, http.StatusOK, "")
}

func (s *servidor) assinar(w http.ResponseWriter, r *http.Request) {
	nome := strings.TrimSpace(r.PostFormValue("nome"))
	if nome == "" {
		s.mostrar(w, http.StatusUnprocessableEntity, "informe o nome")
		return
	}
	s.mu.Lock()
	s.nomes = append(s.nomes, nome)
	s.mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func rotas() http.Handler {
	s := &servidor{}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.inicio)
	mux.HandleFunc("POST /assinar", s.assinar)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
