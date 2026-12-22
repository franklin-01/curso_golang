// Package notas e uma API de notas que nao perde o trabalho de ninguem.
package notas

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
)

const (
	limitePadrao = 20
	limiteMaximo = 100
)

// API atende os pedidos. Crie com Novo.
type API struct {
	banco banco
	mux   *http.ServeMux
}

// Novo abre o banco e prepara as rotas.
func Novo(arquivo string) (*API, error) {
	b, err := abrir(arquivo)
	if err != nil {
		return nil, err
	}
	a := &API{banco: b, mux: http.NewServeMux()}
	a.mux.HandleFunc("GET /notas", a.listar)
	a.mux.HandleFunc("POST /notas", a.criar)
	a.mux.HandleFunc("GET /notas/{id}", a.ver)
	a.mux.HandleFunc("PUT /notas/{id}", a.mudar)
	a.mux.HandleFunc("DELETE /notas/{id}", a.apagar)
	return a, nil
}

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.mux.ServeHTTP(w, r) }

// Fechar fecha o banco.
func (a *API) Fechar() error { return a.banco.db.Close() }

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
	var versao *erroVersao
	switch {
	case errors.Is(err, errNaoExiste):
		responderErro(w, http.StatusNotFound, "nota nao existe")
	case errors.As(err, &versao):
		responder(w, http.StatusConflict, map[string]any{"erro": versao.Error(), "atual": versao.atual})
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
	}
}

type entrada struct {
	Texto  string `json:"texto"`
	Versao int    `json:"versao"`
}

func ler(w http.ResponseWriter, r *http.Request) (entrada, bool) {
	var e entrada
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(&e) != nil || d.Decode(&struct{}{}) != io.EOF {
		responderErro(w, http.StatusBadRequest, "JSON invalido")
		return e, false
	}
	if e.Texto == "" {
		responderErro(w, http.StatusUnprocessableEntity, "informe o texto")
		return e, false
	}
	return e, true
}

func id(r *http.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64) // invalido vira 0
	return n
}

// numero le uma opcao do endereco, entre minimo e maximo.
func numero(q url.Values, nome string, padrao, minimo, maximo int) (int, error) {
	if !q.Has(nome) {
		return padrao, nil
	}
	n, err := strconv.Atoi(q.Get(nome))
	if err != nil || n < minimo || n > maximo {
		return 0, errors.New(nome + " invalido")
	}
	return n, nil
}

func (a *API) listar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limite, err1 := numero(q, "limite", limitePadrao, 1, limiteMaximo)
	depois, err2 := numero(q, "depois", 0, 0, 1<<62)
	if err := errors.Join(err1, err2); err != nil {
		responderErro(w, http.StatusBadRequest, err.Error())
		return
	}
	lista, err := a.banco.listar(r.Context(), int64(depois), limite+1)
	if err != nil {
		falhar(w, r, err)
		return
	}
	var resposta struct {
		Itens   []Nota `json:"itens"`
		Proximo int64  `json:"proximo,omitempty"`
	}
	if len(lista) > limite { // veio uma a mais: ha outra pagina
		lista = lista[:limite]
		resposta.Proximo = lista[limite-1].ID
	}
	resposta.Itens = lista
	responder(w, http.StatusOK, resposta)
}

func (a *API) criar(w http.ResponseWriter, r *http.Request) {
	e, ok := ler(w, r)
	if !ok {
		return
	}
	n, err := a.banco.criar(r.Context(), e.Texto)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusCreated, n)
}

func (a *API) ver(w http.ResponseWriter, r *http.Request) {
	n, err := a.banco.ver(r.Context(), id(r))
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, n)
}

func (a *API) mudar(w http.ResponseWriter, r *http.Request) {
	e, ok := ler(w, r)
	if !ok {
		return
	}
	n, err := a.banco.mudar(r.Context(), Nota{ID: id(r), Texto: e.Texto, Versao: e.Versao})
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, n)
}

func (a *API) apagar(w http.ResponseWriter, r *http.Request) {
	versao, err := strconv.Atoi(r.URL.Query().Get("versao"))
	if err != nil {
		responderErro(w, http.StatusBadRequest, "informe a versao")
		return
	}
	if err := a.banco.apagar(r.Context(), id(r), versao); err != nil {
		falhar(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
