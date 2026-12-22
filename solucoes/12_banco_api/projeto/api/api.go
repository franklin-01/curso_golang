// Package api serve as tarefas por HTTP, em JSON.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"exemplo.com/tarefas/tarefa"
)

const (
	limitePadrao = 20
	limiteMaximo = 100
)

type api struct {
	armazem tarefa.Armazem
}

// Nova cria a API sobre um armazem.
func Nova(a tarefa.Armazem) http.Handler {
	s := api{a}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tarefas", s.listar)
	mux.HandleFunc("POST /tarefas", s.criar)
	mux.HandleFunc("GET /tarefas/{id}", s.ver)
	mux.HandleFunc("PATCH /tarefas/{id}", s.mudar)
	mux.HandleFunc("DELETE /tarefas/{id}", s.apagar)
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
	var invalida *tarefa.ErroValidacao
	switch {
	case errors.Is(err, tarefa.ErrNaoExiste):
		responderErro(w, http.StatusNotFound, "tarefa nao existe")
	case errors.As(err, &invalida):
		responder(w, http.StatusUnprocessableEntity, map[string]any{"erro": "dados invalidos: " + invalida.Error(), "campos": invalida.Campos})
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
	}
}

// entrada tem so os campos que podem ser mandados; nil: nao veio.
type entrada struct {
	Titulo    *string   `json:"titulo"`
	Feita     *bool     `json:"feita"`
	Prazo     *string   `json:"prazo"`
	Etiquetas *[]string `json:"etiquetas"`
}

func (e entrada) aplicar(t tarefa.Tarefa) tarefa.Tarefa {
	if e.Titulo != nil {
		t.Titulo = *e.Titulo
	}
	if e.Feita != nil {
		t.Feita = *e.Feita
	}
	if e.Prazo != nil {
		t.Prazo = *e.Prazo
	}
	if e.Etiquetas != nil {
		t.Etiquetas = *e.Etiquetas
	}
	return t
}

func ler(w http.ResponseWriter, r *http.Request) (entrada, bool) {
	var e entrada
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	err := d.Decode(&e)
	if err == nil && d.Decode(&struct{}{}) != io.EOF {
		err = errors.New("ha mais de um valor")
	}
	if err != nil {
		responderErro(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
	}
	return e, err == nil
}

func id(r *http.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64) // invalido vira 0
	return n
}

func lerFiltro(q url.Values) (tarefa.Filtro, error) {
	f := tarefa.Filtro{Etiqueta: q.Get("etiqueta"), Busca: q.Get("busca"), Limite: limitePadrao}
	if q.Has("feita") {
		feita, err := strconv.ParseBool(q.Get("feita"))
		if err != nil {
			return f, errors.New("feita deve ser true ou false")
		}
		f.Feita = &feita
	}
	var err error
	if q.Has("limite") {
		if f.Limite, err = strconv.Atoi(q.Get("limite")); err != nil || f.Limite < 1 || f.Limite > limiteMaximo {
			return f, fmt.Errorf("limite deve ir de 1 a %d", limiteMaximo)
		}
	}
	if q.Has("depois") {
		if f.Depois, err = strconv.ParseInt(q.Get("depois"), 10, 64); err != nil {
			return f, errors.New("depois deve ser um numero")
		}
	}
	return f, nil
}

func (a api) listar(w http.ResponseWriter, r *http.Request) {
	f, err := lerFiltro(r.URL.Query())
	if err != nil {
		responderErro(w, http.StatusBadRequest, err.Error())
		return
	}
	limite := f.Limite
	f.Limite++ // uma a mais, para saber se ha outra pagina
	lista, err := a.armazem.Listar(r.Context(), f)
	if err != nil {
		falhar(w, r, err)
		return
	}
	var pagina struct {
		Itens   []tarefa.Tarefa `json:"itens"`
		Proximo int64           `json:"proximo,omitempty"`
	}
	if len(lista) > limite {
		lista = lista[:limite]
		pagina.Proximo = lista[limite-1].ID
	}
	pagina.Itens = append([]tarefa.Tarefa{}, lista...)
	responder(w, http.StatusOK, pagina)
}

func (a api) criar(w http.ResponseWriter, r *http.Request) {
	e, ok := ler(w, r)
	if !ok {
		return
	}
	t, err := e.aplicar(tarefa.Tarefa{}).Validar()
	if err == nil {
		t, err = a.armazem.Criar(r.Context(), t)
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/tarefas/%d", t.ID))
	responder(w, http.StatusCreated, t)
}

func (a api) ver(w http.ResponseWriter, r *http.Request) {
	t, err := a.armazem.Ver(r.Context(), id(r))
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, t)
}

func (a api) mudar(w http.ResponseWriter, r *http.Request) {
	e, ok := ler(w, r)
	if !ok {
		return
	}
	t, err := a.armazem.Ver(r.Context(), id(r))
	if err == nil {
		t, err = e.aplicar(t).Validar()
	}
	if err == nil {
		err = a.armazem.Mudar(r.Context(), t)
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, t)
}

func (a api) apagar(w http.ResponseWriter, r *http.Request) {
	if err := a.armazem.Apagar(r.Context(), id(r)); err != nil {
		falhar(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
