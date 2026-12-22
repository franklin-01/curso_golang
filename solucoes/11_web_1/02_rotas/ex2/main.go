package main

import (
	"cmp"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// lerNumero le uma opcao que nao pode ser negativa.
func lerNumero(q url.Values, nome string, padrao int) (int, error) {
	texto := q.Get(nome)
	if texto == "" {
		return padrao, nil
	}
	n, err := strconv.Atoi(texto)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s invalido", nome)
	}
	return n, nil
}

type filtro struct {
	busca    string
	maximo   int // -1: sem maximo
	limite   int // -1: sem limite
	porPreco bool
}

func lerFiltro(q url.Values) (filtro, error) {
	f := filtro{busca: strings.ToLower(q.Get("busca"))}
	var err error
	if f.maximo, err = lerNumero(q, "maximo", -1); err != nil {
		return f, err
	}
	if f.limite, err = lerNumero(q, "limite", -1); err != nil {
		return f, err
	}
	switch q.Get("ordem") {
	case "", "nome":
	case "preco":
		f.porPreco = true
	default:
		return f, fmt.Errorf("ordem invalida")
	}
	return f, nil
}

func (f filtro) aplicar(lista []Produto) []Produto {
	var r []Produto
	for _, p := range lista {
		if strings.Contains(strings.ToLower(p.Nome), f.busca) && (f.maximo < 0 || p.Preco <= f.maximo) {
			r = append(r, p)
		}
	}
	slices.SortFunc(r, func(a, b Produto) int {
		if f.porPreco && a.Preco != b.Preco {
			return cmp.Compare(a.Preco, b.Preco)
		}
		return strings.Compare(a.Nome, b.Nome)
	})
	if f.limite >= 0 && len(r) > f.limite {
		r = r[:f.limite]
	}
	return r
}

func listar(w http.ResponseWriter, r *http.Request) {
	f, err := lerFiltro(r.URL.Query())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	for _, p := range f.aplicar(produtos) {
		fmt.Fprintf(w, "%s: %d\n", p.Nome, p.Preco)
	}
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /produtos", listar)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}
