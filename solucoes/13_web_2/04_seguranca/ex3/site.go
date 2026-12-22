// Package site e um site com recados particulares.
package site

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

// Site com recados particulares. Crie com Novo.
type Site struct {
	db         *sql.DB
	pasta      *os.Root // nao deixa sair da pasta
	senhaCerta func(nome, senha string) bool
	handler    http.Handler

	mu      sync.Mutex
	sessoes map[string]string // do codigo para o nome; protegido por mu
}

// Novo abre o banco. pasta tem os arquivos que todos podem baixar, e
// senhaCerta confere o login.
func Novo(arquivo, pasta string, senhaCerta func(nome, senha string) bool) (*Site, error) {
	raiz, err := os.OpenRoot(pasta)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_pragma=busy_timeout(5000)")
	if err != nil {
		raiz.Close()
		return nil, err
	}
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS recados (id INTEGER PRIMARY KEY, dono TEXT NOT NULL, texto TEXT NOT NULL)")
	if err != nil {
		raiz.Close()
		db.Close()
		return nil, err
	}
	s := &Site{db: db, pasta: raiz, senhaCerta: senhaCerta, sessoes: make(map[string]string)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /entrar", s.entrar)
	mux.HandleFunc("GET /busca", s.buscar)
	mux.HandleFunc("GET /arquivo", s.arquivo)
	mux.HandleFunc("POST /recados", s.criar)
	mux.HandleFunc("GET /recados/{id}", s.ver)
	mux.HandleFunc("POST /recados/{id}/apagar", s.apagar) // muda dados: POST
	s.handler = http.NewCrossOriginProtection().Handler(mux)
	return s, nil
}

func (s *Site) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handler.ServeHTTP(w, r) }

// Fechar fecha o banco e a pasta.
func (s *Site) Fechar() error { return errors.Join(s.db.Close(), s.pasta.Close()) }

// falhar conta o erro para o log, e nao para o visitante.
func falhar(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	http.Error(w, "erro interno", http.StatusInternalServerError)
}

// usuario devolve o nome de quem esta logado. Sem login, responde 401.
func (s *Site) usuario(w http.ResponseWriter, r *http.Request) (string, bool) {
	if c, err := r.Cookie("sessao"); err == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		if nome, ok := s.sessoes[c.Value]; ok {
			return nome, true
		}
	}
	http.Error(w, "entre na sua conta", http.StatusUnauthorized)
	return "", false
}

func voltaSegura(v string) string {
	if !strings.HasPrefix(v, "/") || strings.HasPrefix(v, "//") || strings.Contains(v, `\`) {
		return "/busca"
	}
	return v
}

func (s *Site) entrar(w http.ResponseWriter, r *http.Request) {
	nome := r.PostFormValue("nome")
	if !s.senhaCerta(nome, r.PostFormValue("senha")) {
		http.Error(w, "nome ou senha errados", http.StatusUnprocessableEntity)
		return
	}
	codigo := rand.Text()
	s.mu.Lock()
	s.sessoes[codigo] = nome
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "sessao", Value: codigo, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, voltaSegura(r.PostFormValue("volta")), http.StatusSeeOther)
}

type recado struct {
	ID    int
	Texto string
}

var pagina = template.Must(template.New("").Parse(`<h1>Busca: {{.Q}}</h1>
{{range .Recados}}<p>{{.Texto}}</p><form method="post" action="/recados/{{.ID}}/apagar"><button>Apagar</button></form>
{{end}}`))

func (s *Site) procurar(r *http.Request, nome, q string) ([]recado, error) {
	linhas, err := s.db.QueryContext(r.Context(), "SELECT id, texto FROM recados WHERE dono = ? AND instr(lower(texto), lower(?)) > 0 ORDER BY id", nome, q)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var lista []recado
	for linhas.Next() {
		var rec recado
		if err := linhas.Scan(&rec.ID, &rec.Texto); err != nil {
			return nil, err
		}
		lista = append(lista, rec)
	}
	return lista, linhas.Err()
}

func (s *Site) buscar(w http.ResponseWriter, r *http.Request) {
	nome, ok := s.usuario(w, r)
	if !ok {
		return
	}
	q := r.FormValue("q")
	lista, err := s.procurar(r, nome, q)
	if err != nil {
		falhar(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pagina.Execute(w, map[string]any{"Q": q, "Recados": lista}); err != nil {
		log.Println(err)
	}
}

func (s *Site) arquivo(w http.ResponseWriter, r *http.Request) {
	conteudo, err := s.pasta.ReadFile(r.FormValue("nome"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(conteudo)
}

func (s *Site) criar(w http.ResponseWriter, r *http.Request) {
	nome, ok := s.usuario(w, r)
	if !ok {
		return
	}
	if _, err := s.db.ExecContext(r.Context(), "INSERT INTO recados (dono, texto) VALUES (?, ?)", nome, r.PostFormValue("texto")); err != nil {
		falhar(w, r, err)
		return
	}
	http.Redirect(w, r, "/busca", http.StatusSeeOther)
}

func (s *Site) ver(w http.ResponseWriter, r *http.Request) {
	nome, ok := s.usuario(w, r)
	if !ok {
		return
	}
	var texto string
	err := s.db.QueryRowContext(r.Context(), "SELECT texto FROM recados WHERE id = ? AND dono = ?", r.PathValue("id"), nome).Scan(&texto)
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, texto)
}

func (s *Site) apagar(w http.ResponseWriter, r *http.Request) {
	nome, ok := s.usuario(w, r)
	if !ok {
		return
	}
	resultado, err := s.db.ExecContext(r.Context(), "DELETE FROM recados WHERE id = ? AND dono = ?", r.PathValue("id"), nome)
	if err != nil {
		falhar(w, r, err)
		return
	}
	if n, err := resultado.RowsAffected(); err != nil || n == 0 {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/busca", http.StatusSeeOther)
}
