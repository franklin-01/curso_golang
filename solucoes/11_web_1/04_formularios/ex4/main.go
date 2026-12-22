package main

import (
	"bytes"
	"embed"
	"html/template"
	"log"
	"net/http"
	"net/mail"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed *.html
var arquivos embed.FS

var paginas = template.Must(template.ParseFS(arquivos, "*.html"))

const (
	idadeMinima = 16
	nomeMaximo  = 40
)

type Inscrito struct {
	Nome       string
	Email      string
	Nascimento time.Time
	Temas      []string
}

func idade(nascimento, hoje time.Time) int {
	anos := hoje.Year() - nascimento.Year()
	if nascimento.AddDate(anos, 0, 0).After(hoje) {
		anos-- // ainda nao fez aniversario neste ano
	}
	return anos
}

// Formulario tem os textos como foram digitados.
type Formulario struct {
	Nome, Email, Nascimento string
	Temas                   []string
	Erros                   map[string]string
}

func (f Formulario) TodosTemas() []string     { return []string{"go", "web", "banco"} }
func (f Formulario) Marcado(tema string) bool { return slices.Contains(f.Temas, tema) }

func lerFormulario(r *http.Request) Formulario {
	return Formulario{
		Nome:       strings.TrimSpace(r.PostFormValue("nome")),
		Email:      strings.TrimSpace(r.PostFormValue("email")),
		Nascimento: strings.TrimSpace(r.PostFormValue("nascimento")),
		Temas:      r.PostForm["tema"],
		Erros:      make(map[string]string),
	}
}

// validar preenche Erros. O inscrito so vale se nao houver nenhum.
func (f *Formulario) validar(hoje time.Time) Inscrito {
	i := Inscrito{Nome: f.Nome, Email: f.Email, Temas: f.Temas}
	switch {
	case f.Nome == "":
		f.Erros["nome"] = "informe o nome"
	case utf8.RuneCountInString(f.Nome) > nomeMaximo:
		f.Erros["nome"] = "nome longo demais"
	}
	if e, err := mail.ParseAddress(f.Email); err != nil || e.Address != f.Email {
		f.Erros["email"] = "email invalido"
	}
	var err error
	i.Nascimento, err = time.Parse(time.DateOnly, f.Nascimento)
	switch {
	case err != nil || i.Nascimento.After(hoje):
		f.Erros["nascimento"] = "data invalida"
	case idade(i.Nascimento, hoje) < idadeMinima:
		f.Erros["nascimento"] = "menor de 16 anos"
	}
	if len(f.Temas) == 0 {
		f.Erros["tema"] = "escolha um tema"
	}
	for _, tema := range f.Temas {
		if !slices.Contains(f.TodosTemas(), tema) {
			f.Erros["tema"] = "tema invalido"
		}
	}
	return i
}

type servidor struct {
	hoje func() time.Time

	mu        sync.Mutex
	inscritos []Inscrito // protegido por mu
}

// gravar devolve false se o email ja esta inscrito.
func (s *servidor) gravar(novo Inscrito) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.ContainsFunc(s.inscritos, func(i Inscrito) bool { return strings.EqualFold(i.Email, novo.Email) }) {
		return false
	}
	s.inscritos = append(s.inscritos, novo)
	return true
}

func mostrar(w http.ResponseWriter, status int, nome string, dados any) {
	var buf bytes.Buffer
	if err := paginas.ExecuteTemplate(&buf, nome, dados); err != nil {
		log.Println("template:", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (s *servidor) formulario(w http.ResponseWriter, r *http.Request) {
	mostrar(w, http.StatusOK, "pagina.html", Formulario{})
}

func (s *servidor) inscrever(w http.ResponseWriter, r *http.Request) {
	f := lerFormulario(r)
	i := f.validar(s.hoje())
	if len(f.Erros) == 0 && !s.gravar(i) {
		f.Erros["email"] = "email ja inscrito"
	}
	if len(f.Erros) > 0 {
		mostrar(w, http.StatusUnprocessableEntity, "pagina.html", f)
		return
	}
	http.Redirect(w, r, "/inscritos", http.StatusSeeOther)
}

func (s *servidor) lista(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	inscritos := slices.Clone(s.inscritos)
	s.mu.Unlock()
	slices.SortFunc(inscritos, func(a, b Inscrito) int { return strings.Compare(a.Nome, b.Nome) })

	type linha struct {
		Nome  string
		Idade int
		Temas string
	}
	var linhas []linha
	for _, i := range inscritos {
		linhas = append(linhas, linha{i.Nome, idade(i.Nascimento, s.hoje()), strings.Join(i.Temas, ", ")})
	}
	mostrar(w, http.StatusOK, "inscritos.html", linhas)
}

func rotas(hoje func() time.Time) http.Handler {
	s := &servidor{hoje: hoje}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /inscricao", s.formulario)
	mux.HandleFunc("POST /inscricao", s.inscrever)
	mux.HandleFunc("GET /inscritos", s.lista)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas(time.Now)))
}
