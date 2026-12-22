package main

import (
	"crypto/rand"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"
)

var pagina = template.Must(template.New("").Parse(`<!DOCTYPE html>
<html lang="pt-br"><meta charset="utf-8"><title>Apelido</title>
{{if .}}<p>Oi de novo, {{.}}!</p>
<form method="post" action="/sair"><button>Sair</button></form>
{{else}}<form method="post"><input name="apelido"> <button>Entrar</button></form>
{{end}}</html>`))

type sessoes struct {
	mu       sync.Mutex
	apelidos map[string]string // por codigo; protegido por mu
}

func (s *sessoes) apelido(r *http.Request) string {
	c, err := r.Cookie("sessao")
	if err != nil {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.apelidos[c.Value]
}

func (s *sessoes) inicio(w http.ResponseWriter, r *http.Request) {
	if err := pagina.Execute(w, s.apelido(r)); err != nil {
		log.Println(err)
	}
}

func (s *sessoes) entrar(w http.ResponseWriter, r *http.Request) {
	token := rand.Text()
	s.mu.Lock()
	s.apelidos[token] = r.FormValue("apelido")
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "sessao", Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *sessoes) sair(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("sessao"); err == nil {
		s.mu.Lock()
		delete(s.apelidos, c.Value)
		s.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "sessao", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func main() {
	s := &sessoes{apelidos: make(map[string]string)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.inicio)
	mux.HandleFunc("POST /{$}", s.entrar)
	mux.HandleFunc("POST /sair", s.sair)
	srv := &http.Server{Addr: "localhost:8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("http://localhost:8080 (Ctrl+C para sair)")
	log.Fatal(srv.ListenAndServe())
}
