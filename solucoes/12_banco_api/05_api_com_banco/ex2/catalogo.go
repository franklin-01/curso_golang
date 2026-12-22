// Package catalogo e uma API de categorias e produtos.
package catalogo

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Catalogo atende a API. Crie com Novo.
type Catalogo struct {
	banco banco
	mux   *http.ServeMux
}

// Novo abre o banco e prepara as rotas.
func Novo(arquivo string) (*Catalogo, error) {
	b, err := abrir(arquivo)
	if err != nil {
		return nil, err
	}
	c := &Catalogo{banco: b, mux: http.NewServeMux()}
	c.mux.HandleFunc("GET /categorias", c.listarCategorias)
	c.mux.HandleFunc("POST /categorias", c.criarCategoria)
	c.mux.HandleFunc("DELETE /categorias/{id}", c.apagarCategoria)
	c.mux.HandleFunc("GET /produtos", c.listarProdutos)
	c.mux.HandleFunc("POST /produtos", c.criarProduto)
	return c, nil
}

func (c *Catalogo) ServeHTTP(w http.ResponseWriter, r *http.Request) { c.mux.ServeHTTP(w, r) }

// Fechar fecha o banco.
func (c *Catalogo) Fechar() error { return c.banco.db.Close() }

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
	case errors.Is(err, errRepetida), errors.Is(err, errComItens):
		responderErro(w, http.StatusConflict, err.Error())
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
	}
}

func ler(w http.ResponseWriter, r *http.Request, destino any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	err := d.Decode(destino)
	if err == nil && d.Decode(&struct{}{}) != io.EOF {
		err = errors.New("ha mais de um valor")
	}
	if err != nil {
		responderErro(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
	}
	return err == nil
}

func (c *Catalogo) listarCategorias(w http.ResponseWriter, r *http.Request) {
	lista, err := c.banco.categorias(r.Context())
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, lista)
}

func (c *Catalogo) criarCategoria(w http.ResponseWriter, r *http.Request) {
	var dados struct {
		Nome string `json:"nome"`
	}
	if !ler(w, r, &dados) {
		return
	}
	dados.Nome = strings.TrimSpace(dados.Nome)
	if dados.Nome == "" {
		responderErro(w, http.StatusUnprocessableEntity, "informe o nome")
		return
	}
	id, err := c.banco.criarCategoria(r.Context(), dados.Nome)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusCreated, map[string]any{"id": id, "nome": dados.Nome})
}

func (c *Catalogo) apagarCategoria(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64) // invalido vira 0
	if err := c.banco.apagarCategoria(r.Context(), id); err != nil {
		falhar(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c *Catalogo) listarProdutos(w http.ResponseWriter, r *http.Request) {
	var categoriaID int64
	if texto := r.URL.Query().Get("categoria"); texto != "" {
		var err error
		if categoriaID, err = strconv.ParseInt(texto, 10, 64); err != nil || categoriaID < 1 {
			responderErro(w, http.StatusBadRequest, "categoria invalida")
			return
		}
	}
	lista, err := c.banco.produtos(r.Context(), categoriaID)
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusOK, lista)
}

func (c *Catalogo) criarProduto(w http.ResponseWriter, r *http.Request) {
	var dados struct {
		Nome        string `json:"nome"`
		Preco       int    `json:"preco"`
		CategoriaID int64  `json:"categoria_id"`
	}
	if !ler(w, r, &dados) {
		return
	}
	dados.Nome = strings.TrimSpace(dados.Nome)
	if dados.Nome == "" || dados.Preco < 0 {
		responderErro(w, http.StatusUnprocessableEntity, "informe o nome, e um preco que nao seja negativo")
		return
	}
	id, err := c.banco.criarProduto(r.Context(), dados.Nome, dados.Preco, dados.CategoriaID)
	if errors.Is(err, errNaoExiste) {
		responderErro(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	responder(w, http.StatusCreated, map[string]any{"id": id, "nome": dados.Nome, "preco": dados.Preco, "categoria_id": dados.CategoriaID})
}
