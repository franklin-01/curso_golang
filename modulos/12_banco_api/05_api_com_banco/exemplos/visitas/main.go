package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

// As regras.

var ErrNome = errors.New("informe o nome")

type Visita struct {
	ID     int64     `json:"id"`
	Nome   string    `json:"nome"`
	Quando time.Time `json:"quando"`
}

type Armazem interface {
	Criar(ctx context.Context, v Visita) (Visita, error)
	Listar(ctx context.Context) ([]Visita, error)
}

// O banco.

type Banco struct{ db *sql.DB }

func Abrir(arquivo string) (*Banco, error) {
	db, err := sql.Open("sqlite", "file:"+arquivo+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(wal)")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS visitas (id INTEGER PRIMARY KEY, nome TEXT NOT NULL, quando TEXT NOT NULL)")
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Banco{db}, nil
}

func (b *Banco) Criar(ctx context.Context, v Visita) (Visita, error) {
	r, err := b.db.ExecContext(ctx, "INSERT INTO visitas (nome, quando) VALUES (?, ?)", v.Nome, v.Quando.Format(time.RFC3339))
	if err != nil {
		return Visita{}, err
	}
	v.ID, err = r.LastInsertId()
	return v, err
}

func (b *Banco) Listar(ctx context.Context) ([]Visita, error) {
	linhas, err := b.db.QueryContext(ctx, "SELECT id, nome, quando FROM visitas ORDER BY id DESC LIMIT 20")
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []Visita{}
	for linhas.Next() {
		var v Visita
		var quando string
		if err := linhas.Scan(&v.ID, &v.Nome, &quando); err != nil {
			return nil, err
		}
		if v.Quando, err = time.Parse(time.RFC3339, quando); err != nil {
			return nil, err
		}
		lista = append(lista, v)
	}
	return lista, linhas.Err()
}

// O HTTP.

type API struct{ armazem Armazem }

func responder(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(dados)
}

func falhar(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, ErrNome) {
		responder(w, http.StatusUnprocessableEntity, map[string]string{"erro": err.Error()})
		return
	}
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	responder(w, http.StatusInternalServerError, map[string]string{"erro": "erro interno"})
}

func (a API) listar(w http.ResponseWriter, r *http.Request) {
	lista, err := a.armazem.Listar(r.Context())
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, lista)
}

func (a API) criar(w http.ResponseWriter, r *http.Request) {
	v := Visita{Nome: r.PathValue("nome"), Quando: time.Now().UTC().Truncate(time.Second)}
	if v.Nome == "ninguem" {
		falhar(w, r, ErrNome)
		return
	}
	v, err := a.armazem.Criar(r.Context(), v)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusCreated, v)
}

func main() {
	banco, err := Abrir("visitas.db")
	if err != nil {
		log.Fatal(err)
	}
	api := API{banco}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /visitas", api.listar)
	mux.HandleFunc("POST /visitas/{nome}", api.criar)
	srv := &http.Server{Addr: "localhost:8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	fmt.Println("curl -X POST http://localhost:8080/visitas/Ana")
	fmt.Println("curl http://localhost:8080/visitas")
	log.Fatal(srv.ListenAndServe())
}
