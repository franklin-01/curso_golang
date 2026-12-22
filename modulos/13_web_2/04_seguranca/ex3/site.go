// Package site tem falhas de seguranca. Conserte-as.
package site

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

// Site com recados particulares. Crie com Novo.
type Site struct {
	db         *sql.DB
	pasta      string
	senhaCerta func(nome, senha string) bool
	mux        *http.ServeMux

	mu      sync.Mutex
	sessoes map[string]string // do codigo para o nome; protegido por mu
}

// Novo abre o banco. pasta tem os arquivos que todos podem baixar, e
// senhaCerta confere o login.
func Novo(arquivo, pasta string, senhaCerta func(nome, senha string) bool) (*Site, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS recados (id INTEGER PRIMARY KEY, dono TEXT NOT NULL, texto TEXT NOT NULL)")
	if err != nil {
		db.Close()
		return nil, err
	}
	s := &Site{db: db, pasta: pasta, senhaCerta: senhaCerta, mux: http.NewServeMux(), sessoes: make(map[string]string)}
	s.mux.HandleFunc("POST /entrar", s.entrar)
	s.mux.HandleFunc("GET /busca", s.buscar)
	s.mux.HandleFunc("GET /arquivo", s.arquivo)
	s.mux.HandleFunc("POST /recados", s.criar)
	s.mux.HandleFunc("GET /recados/{id}", s.ver)
	s.mux.HandleFunc("GET /recados/{id}/apagar", s.apagar)
	return s, nil
}

func (s *Site) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

// Fechar fecha o banco.
func (s *Site) Fechar() error { return s.db.Close() }

func falhar(w http.ResponseWriter, err error) {
	http.Error(w, "erro: "+err.Error(), http.StatusInternalServerError)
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

func (s *Site) entrar(w http.ResponseWriter, r *http.Request) {
	nome := r.PostFormValue("nome")
	if !s.senhaCerta(nome, r.PostFormValue("senha")) {
		http.Error(w, "nome ou senha errados", http.StatusUnprocessableEntity)
		return
	}
	s.mu.Lock()
	codigo := fmt.Sprint(1000 + len(s.sessoes))
	s.sessoes[codigo] = nome
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "sessao", Value: codigo, Path: "/"})
	volta := r.PostFormValue("volta")
	if volta == "" {
		volta = "/busca"
	}
	http.Redirect(w, r, volta, http.StatusSeeOther)
}

func (s *Site) buscar(w http.ResponseWriter, r *http.Request) {
	nome, ok := s.usuario(w, r)
	if !ok {
		return
	}
	q := r.FormValue("q")
	linhas, err := s.db.Query("SELECT id, texto FROM recados WHERE dono = '" + nome + "' AND texto LIKE '%" + q + "%' ORDER BY id")
	if err != nil {
		falhar(w, err)
		return
	}
	defer linhas.Close()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<h1>Busca: %s</h1>\n", q)
	for linhas.Next() {
		var id int
		var texto string
		if err := linhas.Scan(&id, &texto); err != nil {
			falhar(w, err)
			return
		}
		fmt.Fprintf(w, "<p>%s</p><form method=\"post\" action=\"/recados/%d/apagar\"><button>Apagar</button></form>\n", texto, id)
	}
}

func (s *Site) arquivo(w http.ResponseWriter, r *http.Request) {
	conteudo, err := os.ReadFile(filepath.Join(s.pasta, r.FormValue("nome")))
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
	if _, err := s.db.Exec("INSERT INTO recados (dono, texto) VALUES (?, ?)", nome, r.PostFormValue("texto")); err != nil {
		falhar(w, err)
		return
	}
	http.Redirect(w, r, "/busca", http.StatusSeeOther)
}

func (s *Site) ver(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.usuario(w, r); !ok {
		return
	}
	var texto string
	err := s.db.QueryRow("SELECT texto FROM recados WHERE id = ?", r.PathValue("id")).Scan(&texto)
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		falhar(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, texto)
}

func (s *Site) apagar(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.usuario(w, r); !ok {
		return
	}
	resultado, err := s.db.Exec("DELETE FROM recados WHERE id = ?", r.PathValue("id"))
	if err != nil {
		falhar(w, err)
		return
	}
	if n, _ := resultado.RowsAffected(); n == 0 {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/busca", http.StatusSeeOther)
}
