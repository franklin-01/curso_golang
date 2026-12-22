// Package tema lembra o tema que o visitante escolheu.
package tema

import (
	"html/template"
	"log"
	"net/http"
	"slices"
)

const umAno = 365 * 24 * 60 * 60 // em segundos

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

func temaDe(r *http.Request) string {
	c, err := r.Cookie("tema")
	if err != nil || !slices.Contains(temas, c.Value) {
		return temas[0]
	}
	return c.Value
}

func inicio(w http.ResponseWriter, r *http.Request) {
	dados := map[string]any{"Atual": temaDe(r), "Temas": temas}
	if err := pagina.Execute(w, dados); err != nil {
		log.Println(err)
	}
}

func mudar(w http.ResponseWriter, r *http.Request) {
	novo := r.PostFormValue("tema")
	if !slices.Contains(temas, novo) {
		http.Error(w, "tema desconhecido", http.StatusUnprocessableEntity)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "tema", Value: novo, Path: "/", MaxAge: umAno, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
