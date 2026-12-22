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

type Servico struct {
	Nome  string
	Preco int // em centavos
}

func servicos() []Servico {
	return []Servico{{"Troca de oleo", 12000}, {"Alinhamento", 8990}}
}

type Pagina struct {
	Titulo  string
	Caminho string
	Dados   any
}

func reais(centavos int) string {
	return fmt.Sprintf("R$ %d,%02d", centavos/100, centavos%100)
}

func carregar(nome string) *template.Template {
	t := template.New("").Funcs(template.FuncMap{"reais": reais})
	return template.Must(t.ParseFS(arquivos, "paginas/layout.html", "paginas/"+nome))
}

// pagina cria um handler que mostra um arquivo dentro do layout.
func pagina(arquivo, titulo string, status int, dados any) http.HandlerFunc {
	t := carregar(arquivo)
	return func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		p := Pagina{Titulo: titulo, Caminho: r.URL.Path, Dados: dados}
		if err := t.ExecuteTemplate(&buf, "layout.html", p); err != nil {
			log.Println("template:", err)
			http.Error(w, "erro interno", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		buf.WriteTo(w)
	}
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", pagina("inicio.html", "Inicio", http.StatusOK, nil))
	mux.HandleFunc("GET /precos", pagina("precos.html", "Precos", http.StatusOK, servicos()))
	mux.HandleFunc("GET /", pagina("erro.html", "Nao encontrada", http.StatusNotFound, nil))
	mux.Handle("GET /estatico/", http.FileServerFS(arquivos))
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
