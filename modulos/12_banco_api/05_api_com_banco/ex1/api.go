// Package receitas e uma API de receitas, com SQLite.
package receitas

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

var (
	ErrNaoExiste = errors.New("receita nao existe")
	ErrRepetida  = errors.New("ja existe uma receita com esse nome")
)

type Receita struct {
	ID      int64  `json:"id"`
	Nome    string `json:"nome"`
	Minutos int    `json:"minutos"`
}

type Armazem interface {
	Criar(ctx context.Context, r Receita) (Receita, error)
	Ver(ctx context.Context, id int64) (Receita, error)
	Listar(ctx context.Context, maximo int) ([]Receita, error)
	Apagar(ctx context.Context, id int64) error
}

type api struct{ armazem Armazem }

// Nova cria a API sobre um armazem.
func Nova(a Armazem) http.Handler {
	s := api{a}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /receitas", s.listar)
	mux.HandleFunc("POST /receitas", s.criar)
	mux.HandleFunc("GET /receitas/{id}", s.ver)
	mux.HandleFunc("DELETE /receitas/{id}", s.apagar)
	return mux
}

func responder(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(dados); err != nil {
		log.Println("responder:", err)
	}
}

func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responder(w, status, map[string]string{"erro": mensagem})
}

func falhar(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNaoExiste):
		responderErro(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrRepetida):
		responderErro(w, http.StatusConflict, err.Error())
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
	}
}

func (s api) listar(w http.ResponseWriter, r *http.Request) {
	maximo := 0
	if texto := r.URL.Query().Get("maximo"); texto != "" {
		var err error
		if maximo, err = strconv.Atoi(texto); err != nil || maximo < 1 {
			responderErro(w, http.StatusBadRequest, "maximo invalido")
			return
		}
	}
	lista, err := s.armazem.Listar(r.Context(), maximo)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, append([]Receita{}, lista...))
}

func (s api) criar(w http.ResponseWriter, r *http.Request) {
	var rec Receita
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&rec); err != nil {
		responderErro(w, http.StatusBadRequest, "JSON invalido")
		return
	}
	if rec.Nome == "" || rec.Minutos < 1 {
		responderErro(w, http.StatusUnprocessableEntity, "informe o nome e os minutos")
		return
	}
	rec, err := s.armazem.Criar(r.Context(), rec)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusCreated, rec)
}

func (s api) ver(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64) // invalido vira 0
	rec, err := s.armazem.Ver(r.Context(), id)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, rec)
}

func (s api) apagar(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := s.armazem.Apagar(r.Context(), id); err != nil {
		falhar(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
