// Package loja e uma loja com carrinho de compras.
package loja

import (
	"fmt"
	"html/template"
	"log"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"time"
)

const maximo = 99

// Produto a venda. O preco e em centavos.
type Produto struct {
	ID    int
	Nome  string
	Preco int
}

func reais(centavos int) string { return fmt.Sprintf("R$ %d,%02d", centavos/100, centavos%100) }

var paginas = template.Must(template.New("").Funcs(template.FuncMap{"reais": reais}).Parse(`
{{define "inicio"}}<!DOCTYPE html>
<html lang="pt-br"><title>Loja</title>
<p><a href="/carrinho">Carrinho: {{.Itens}} itens</a></p>
{{range .Produtos}}<form method="post" action="/carrinho">
{{.Nome}} {{reais .Preco}}
<input type="hidden" name="produto" value="{{.ID}}">
<input type="number" name="quantidade" value="1" min="1" max="99">
<button>Comprar</button></form>
{{end}}</html>{{end}}
{{define "carrinho"}}<!DOCTYPE html>
<html lang="pt-br"><title>Carrinho</title>
{{if .Linhas}}<ul>
{{range .Linhas}}<li>{{.Quantidade}} x {{.Nome}} = {{reais .Total}}</li>
{{end}}</ul>
<p>Total: {{reais .Total}}</p>
<form method="post" action="/carrinho/esvaziar"><button>Esvaziar</button></form>
{{else}}<p>Carrinho vazio</p>
{{end}}</html>{{end}}`))

type carrinho map[int]int // do ID para a quantidade

type loja struct {
	produtos []Produto
	sessoes  *Gerente[carrinho]
}

// Nova cria a loja.
func Nova(produtos []Produto, agora func() time.Time) http.Handler {
	l := &loja{produtos: produtos, sessoes: Novo[carrinho](2*time.Hour, agora)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", l.inicio)
	mux.HandleFunc("GET /carrinho", l.ver)
	mux.HandleFunc("POST /carrinho", l.comprar)
	mux.HandleFunc("POST /carrinho/esvaziar", l.esvaziar)
	return mux
}

func mostrar(w http.ResponseWriter, pagina string, dados any) {
	if err := paginas.ExecuteTemplate(w, pagina, dados); err != nil {
		log.Println(err)
	}
}

// carrinho devolve uma copia, que pode ser lida sem protecao.
func (l *loja) carrinho(r *http.Request) carrinho {
	var copia carrinho
	l.sessoes.Mudar(r, func(c *carrinho) { copia = maps.Clone(*c) })
	return copia
}

func (l *loja) inicio(w http.ResponseWriter, r *http.Request) {
	itens := 0
	for _, n := range l.carrinho(r) {
		itens += n
	}
	mostrar(w, "inicio", map[string]any{"Itens": itens, "Produtos": l.produtos})
}

func (l *loja) ver(w http.ResponseWriter, r *http.Request) {
	type linha struct {
		Nome              string
		Quantidade, Total int
	}
	var linhas []linha
	total, c := 0, l.carrinho(r)
	for _, p := range l.produtos {
		if n := c[p.ID]; n > 0 {
			linhas = append(linhas, linha{p.Nome, n, n * p.Preco})
			total += n * p.Preco
		}
	}
	mostrar(w, "carrinho", map[string]any{"Linhas": linhas, "Total": total})
}

func (l *loja) comprar(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PostFormValue("produto"))
	if err != nil || !slices.ContainsFunc(l.produtos, func(p Produto) bool { return p.ID == id }) {
		http.Error(w, "produto desconhecido", http.StatusUnprocessableEntity)
		return
	}
	n, err := strconv.Atoi(r.PostFormValue("quantidade"))
	if err != nil || n < 1 || n > maximo {
		http.Error(w, "quantidade de 1 a 99", http.StatusUnprocessableEntity)
		return
	}
	passou := false
	existe := l.sessoes.Mudar(r, func(c *carrinho) {
		if passou = (*c)[id]+n > maximo; !passou {
			(*c)[id] += n
		}
	})
	if passou {
		http.Error(w, "no maximo 99 de cada produto", http.StatusUnprocessableEntity)
		return
	}
	if !existe {
		l.sessoes.Criar(w, carrinho{id: n})
	}
	http.Redirect(w, r, "/carrinho", http.StatusSeeOther)
}

func (l *loja) esvaziar(w http.ResponseWriter, r *http.Request) {
	l.sessoes.Encerrar(w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
