// Package documentos e uma API de documentos compartilhados.
package documentos

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
)

var errProibido = errors.New("voce nao pode fazer isso")

// API atende os pedidos. Crie com Novo.
type API struct {
	banco banco
	quem  func(*http.Request) string
	mux   *http.ServeMux
}

// Novo abre o banco e prepara as rotas.
func Novo(arquivo string, quem func(*http.Request) string) (*API, error) {
	b, err := abrir(arquivo)
	if err != nil {
		return nil, err
	}
	a := &API{banco: b, quem: quem, mux: http.NewServeMux()}
	a.mux.HandleFunc("GET /documentos", a.listar)
	a.mux.HandleFunc("POST /documentos", a.criar)
	a.mux.HandleFunc("GET /documentos/{id}", a.ver)
	a.mux.HandleFunc("PUT /documentos/{id}", a.mudar)
	a.mux.HandleFunc("DELETE /documentos/{id}", a.apagar)
	a.mux.HandleFunc("PUT /documentos/{id}/pessoas/{nome}", a.compartilhar)
	a.mux.HandleFunc("DELETE /documentos/{id}/pessoas/{nome}", a.tirar)
	return a, nil
}

// ServeHTTP exige login em todas as rotas.
func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if a.quem(r) == "" {
		responderErro(w, http.StatusUnauthorized, "entre na sua conta")
		return
	}
	a.mux.ServeHTTP(w, r)
}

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
	switch {
	case errors.Is(err, errNaoExiste):
		responderErro(w, http.StatusNotFound, err.Error())
	case errors.Is(err, errProibido):
		responderErro(w, http.StatusForbidden, err.Error())
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
	}
}

func ler(w http.ResponseWriter, r *http.Request, destino any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(destino) != nil || d.Decode(&struct{}{}) != io.EOF {
		responderErro(w, http.StatusBadRequest, "JSON invalido")
		return false
	}
	return true
}

func lerTexto(w http.ResponseWriter, r *http.Request) (string, bool) {
	var e struct {
		Texto string `json:"texto"`
	}
	if !ler(w, r, &e) {
		return "", false
	}
	if e.Texto == "" {
		responderErro(w, http.StatusUnprocessableEntity, "informe o texto")
		return "", false
	}
	return e.Texto, true
}

// buscar devolve o documento do endereco, se quem pediu tem um dos papeis.
// E o unico lugar que decide as permissoes.
func (a *API) buscar(r *http.Request, papeis ...string) (documento, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return documento{}, errNaoExiste
	}
	lista, err := a.banco.ver(r.Context(), a.quem(r), id)
	if err != nil {
		return documento{}, err
	}
	if len(lista) == 0 {
		return documento{}, errNaoExiste
	}
	if !slices.Contains(papeis, lista[0].Papel) {
		return documento{}, errProibido
	}
	return lista[0], nil
}

func (a *API) listar(w http.ResponseWriter, r *http.Request) {
	lista, err := a.banco.ver(r.Context(), a.quem(r), 0)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, lista)
}

func (a *API) criar(w http.ResponseWriter, r *http.Request) {
	texto, ok := lerTexto(w, r)
	if !ok {
		return
	}
	d, err := a.banco.criar(r.Context(), a.quem(r), texto)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusCreated, d)
}

func (a *API) ver(w http.ResponseWriter, r *http.Request) {
	d, err := a.buscar(r, papelDono, papelEditor, papelLeitor)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, d)
}

func (a *API) mudar(w http.ResponseWriter, r *http.Request) {
	d, err := a.buscar(r, papelDono, papelEditor)
	if err != nil {
		falhar(w, r, err)
		return
	}
	texto, ok := lerTexto(w, r)
	if !ok {
		return
	}
	if err := a.banco.executar(r.Context(), "UPDATE documentos SET texto = ? WHERE id = ?", texto, d.ID); err != nil {
		falhar(w, r, err)
		return
	}
	d.Texto = texto
	responder(w, http.StatusOK, d)
}

// concluir responde 204, ou o erro.
func concluir(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		falhar(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) apagar(w http.ResponseWriter, r *http.Request) {
	d, err := a.buscar(r, papelDono)
	if err == nil {
		err = a.banco.executar(r.Context(), "DELETE FROM documentos WHERE id = ?", d.ID)
	}
	concluir(w, r, err)
}

func (a *API) compartilhar(w http.ResponseWriter, r *http.Request) {
	d, err := a.buscar(r, papelDono)
	if err != nil {
		falhar(w, r, err)
		return
	}
	var e struct {
		Papel string `json:"papel"`
	}
	if !ler(w, r, &e) {
		return
	}
	nome := r.PathValue("nome")
	if nome == d.Dono || (e.Papel != papelLeitor && e.Papel != papelEditor) {
		responderErro(w, http.StatusUnprocessableEntity, "o papel deve ser leitor ou editor, e nao pode ser o do dono")
		return
	}
	concluir(w, r, a.banco.compartilhar(r.Context(), d.ID, nome, e.Papel))
}

func (a *API) tirar(w http.ResponseWriter, r *http.Request) {
	nome := r.PathValue("nome")
	papeis := []string{papelDono}
	if nome == a.quem(r) { // qualquer um pode sair
		papeis = append(papeis, papelEditor, papelLeitor)
	}
	d, err := a.buscar(r, papeis...)
	if err == nil {
		err = a.banco.executar(r.Context(), "DELETE FROM pessoas WHERE documento_id = ? AND nome = ?", d.ID, nome)
	}
	concluir(w, r, err)
}
