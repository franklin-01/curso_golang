package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"
)

//go:embed cardapio.html
var texto string

var pagina = template.Must(template.New("cardapio").Parse(texto))

type Prato struct {
	Nome        string
	Preco       int
	Vegetariano bool
}

type Cardapio struct {
	Titulo string
	Pratos []Prato
}

func mostrar(c Cardapio) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := pagina.Execute(w, c); err != nil {
			log.Println(err)
		}
	}
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", mostrar(Cardapio{"Almoco", []Prato{{"Feijoada", 40, false}, {"Salada", 20, true}}}))
	mux.HandleFunc("GET /vazio", mostrar(Cardapio{Titulo: "Jantar"}))
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
