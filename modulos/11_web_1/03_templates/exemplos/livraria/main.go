package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

//go:embed paginas estatico
var arquivos embed.FS

type Livro struct {
	ID     int
	Titulo string
	Preco  int // em centavos
	Resumo string
}

var livros = []Livro{
	{1, "Dom Casmurro", 3990, "Capitu traiu ou nao?"},
	{2, "HTML para <todos>", 5500, ""},
}

func reais(c int) string { return fmt.Sprintf("R$ %d,%02d", c/100, c%100) }

func pagina(nome string) *template.Template {
	t := template.New("").Funcs(template.FuncMap{"reais": reais})
	return template.Must(t.ParseFS(arquivos, "paginas/layout.html", "paginas/"+nome))
}

var (
	paginaLista = pagina("lista.html")
	paginaLivro = pagina("livro.html")
)

func mostrar(w http.ResponseWriter, t *template.Template, dados any) {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout.html", dados); err != nil {
		log.Println("template:", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	buf.WriteTo(w)
}

func lista(w http.ResponseWriter, r *http.Request) { mostrar(w, paginaLista, livros) }

func livro(w http.ResponseWriter, r *http.Request) {
	for _, l := range livros {
		if fmt.Sprint(l.ID) == r.PathValue("id") {
			mostrar(w, paginaLivro, l)
			return
		}
	}
	http.NotFound(w, r)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", lista)
	mux.HandleFunc("GET /livros/{id}", livro)
	mux.Handle("GET /estatico/", http.FileServerFS(arquivos))
	return mux
}

func main() {
	fmt.Println("Abra http://localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
