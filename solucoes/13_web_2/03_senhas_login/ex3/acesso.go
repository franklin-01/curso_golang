// Package acesso e um site com paginas que exigem login.
package acesso

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var paginas = template.Must(template.New("").Parse(`
{{define "entrar"}}<!DOCTYPE html>
<html lang="pt-br"><title>Entrar</title>
{{with .Erro}}<p class="erro">{{.}}</p>{{end}}
<form method="post" action="/entrar">
<p><label>Nome <input name="nome" value="{{.Nome}}"></label></p>
<p><label>Senha <input name="senha" type="password"></label></p>
<input name="volta" type="hidden" value="{{.Volta}}">
<button>Entrar</button></form></html>{{end}}
{{define "inicio"}}<!DOCTYPE html>
<html lang="pt-br"><title>Inicio</title><p>Oi, {{.}}</p>
<form method="post" action="/sair"><button>Sair</button></form></html>{{end}}
{{define "conta"}}<!DOCTYPE html>
<html lang="pt-br"><title>Conta</title><p>A conta de {{.}}</p></html>{{end}}`))

type site struct {
	contas  map[string]string
	falso   []byte // hash comparado quando o nome nao existe
	sessoes *Gerente[string]
}

// Novo cria o site. contas liga os nomes aos hashes das senhas.
func Novo(contas map[string]string, agora func() time.Time) http.Handler {
	falso, err := bcrypt.GenerateFromPassword([]byte("ninguem usa esta senha"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	s := &site{contas: contas, falso: falso, sessoes: novoGerente[string](time.Hour, agora)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /entrar", s.formulario)
	mux.HandleFunc("POST /entrar", s.entrar)
	mux.HandleFunc("POST /sair", s.sair)
	mux.HandleFunc("GET /{$}", s.exigeLogin(func(w http.ResponseWriter, r *http.Request) {
		mostrar(w, http.StatusOK, "inicio", usuario(r.Context()))
	}))
	mux.HandleFunc("GET /conta", s.exigeLogin(func(w http.ResponseWriter, r *http.Request) {
		mostrar(w, http.StatusOK, "conta", usuario(r.Context()))
	}))
	return mux
}

func mostrar(w http.ResponseWriter, status int, pagina string, dados any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := paginas.ExecuteTemplate(w, pagina, dados); err != nil {
		log.Println(err)
	}
}

type chave int

const chaveUsuario chave = 0

func usuario(ctx context.Context) string {
	nome, _ := ctx.Value(chaveUsuario).(string)
	return nome
}

func (s *site) exigeLogin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		nome, ok := s.sessoes.Ler(r)
		if !ok {
			volta := url.Values{"volta": {r.URL.RequestURI()}}
			http.Redirect(w, r, "/entrar?"+volta.Encode(), http.StatusSeeOther)
			return
		}
		h(w, r.WithContext(context.WithValue(r.Context(), chaveUsuario, nome)))
	}
}

// voltaSegura so aceita caminhos deste site.
func voltaSegura(v string) string {
	if !strings.HasPrefix(v, "/") || strings.HasPrefix(v, "//") || strings.Contains(v, `\`) {
		return "/"
	}
	return v
}

type formulario struct{ Nome, Volta, Erro string }

func (s *site) formulario(w http.ResponseWriter, r *http.Request) {
	mostrar(w, http.StatusOK, "entrar", formulario{Volta: voltaSegura(r.FormValue("volta"))})
}

func (s *site) senhaCerta(nome, senha string) bool {
	hash, existe := s.contas[nome]
	if !existe {
		bcrypt.CompareHashAndPassword(s.falso, []byte(senha)) // so pelo tempo
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(senha)) == nil
}

func (s *site) entrar(w http.ResponseWriter, r *http.Request) {
	f := formulario{Nome: r.PostFormValue("nome"), Volta: voltaSegura(r.PostFormValue("volta"))}
	if !s.senhaCerta(f.Nome, r.PostFormValue("senha")) {
		f.Erro = "nome ou senha errados"
		mostrar(w, http.StatusUnprocessableEntity, "entrar", f)
		return
	}
	s.sessoes.Criar(w, r, f.Nome)
	http.Redirect(w, r, f.Volta, http.StatusSeeOther)
}

func (s *site) sair(w http.ResponseWriter, r *http.Request) {
	s.sessoes.Encerrar(w, r)
	http.Redirect(w, r, "/entrar", http.StatusSeeOther)
}
