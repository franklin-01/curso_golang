package main

import (
	"bytes"
	_ "embed"
	"html/template"
	"log"
	"net/http"
	"strings"
)

//go:embed perfil.html
var texto string

var pagina = template.Must(template.New("perfil").Funcs(template.FuncMap{
	"juntar": func(lista []string) string { return strings.Join(lista, ", ") },
}).Parse(texto))

type Perfil struct {
	Nome       string
	Site       string
	Interesses []string
}

func perfil(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p := Perfil{Nome: q.Get("nome"), Site: q.Get("site"), Interesses: q["interesse"]}
	if p.Nome == "" {
		http.Error(w, "falta o nome", http.StatusBadRequest)
		return
	}
	var buf bytes.Buffer
	if err := pagina.Execute(&buf, p); err != nil {
		log.Println("template:", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	buf.WriteTo(w)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /perfil", perfil)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
