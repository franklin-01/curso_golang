// Package tema lembra o tema que o visitante escolheu.
package tema

import (
	"html/template"
	"log"
	"net/http"
)

var temas = []string{"claro", "escuro"}

var pagina = template.Must(template.New("").Parse(`<!DOCTYPE html>
<html lang="pt-br" class="{{.Atual}}"><title>Tema</title>
<form method="post" action="/tema">
{{range .Temas}}<button name="tema" value="{{.}}">{{.}}</button>
{{end}}</form></html>`))

// Novo cria o site.
func Novo() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", inicio)
	mux.HandleFunc("POST /tema", mudar)
	return mux
}

func inicio(w http.ResponseWriter, r *http.Request) {
	atual := "claro" // complete: use o cookie
	dados := map[string]any{"Atual": atual, "Temas": temas}
	if err := pagina.Execute(w, dados); err != nil {
		log.Println(err)
	}
}

func mudar(w http.ResponseWriter, r *http.Request) {
	// complete
}
