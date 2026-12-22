// Package medidor mostra quanto tempo cada rota gasta.
package medidor

import (
	"cmp"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"
)

type medida struct {
	pedidos, erros int
	total, maior   time.Duration
}

// Medidor junta os tempos. Ele mesmo e um handler, com o relatorio.
type Medidor struct {
	agora func() time.Time

	mu    sync.Mutex
	rotas map[string]medida // protegido por mu
}

// Novo cria um medidor vazio.
func Novo(agora func() time.Time) *Medidor {
	return &Medidor{agora: agora, rotas: make(map[string]medida)}
}

type gravador struct {
	http.ResponseWriter
	status int
}

func (g *gravador) WriteHeader(status int) {
	if g.status == 0 {
		g.status = status
	}
	g.ResponseWriter.WriteHeader(status)
}

func (g *gravador) Unwrap() http.ResponseWriter { return g.ResponseWriter }

func (m *Medidor) anotar(rota string, tempo time.Duration, erro bool) {
	if rota == "" {
		rota = "(sem rota)"
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	d := m.rotas[rota]
	d.pedidos++
	if erro {
		d.erros++
	}
	d.total += tempo
	d.maior = max(d.maior, tempo)
	m.rotas[rota] = d
}

// Medir anota cada pedido atendido por h.
func (m *Medidor) Medir(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := m.agora()
		g := &gravador{ResponseWriter: w}
		terminou := false
		defer func() {
			m.anotar(r.Pattern, m.agora().Sub(inicio), !terminou || g.status >= 500)
		}()
		h.ServeHTTP(g, r)
		terminou = true
	})
}

func (m *Medidor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	rotas := maps.Clone(m.rotas)
	m.mu.Unlock()
	nomes := slices.SortedFunc(maps.Keys(rotas), func(a, b string) int {
		return cmp.Or(cmp.Compare(rotas[b].total, rotas[a].total), cmp.Compare(a, b))
	})
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	for _, nome := range nomes {
		d := rotas[nome]
		fmt.Fprintf(w, "%s pedidos=%d erros=%d media=%v maior=%v\n", nome, d.pedidos, d.erros, d.total/time.Duration(d.pedidos), d.maior)
	}
}
