// Package metricas conta e mede os pedidos de um servidor.
package metricas

import (
	"cmp"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type rotaStatus struct {
	rota   string
	status int
}

// Metricas de um servidor. Crie com Novas.
type Metricas struct {
	agora func() time.Time

	mu        sync.Mutex // protege o que vem abaixo
	andamento int
	totais    map[rotaStatus]int
	somas     map[string]time.Duration
}

// Novas usa agora como relogio.
func Novas(agora func() time.Time) *Metricas {
	return &Metricas{agora: agora, totais: make(map[rotaStatus]int), somas: make(map[string]time.Duration)}
}

type resposta struct {
	http.ResponseWriter
	status int
}

func (r *resposta) WriteHeader(status int) {
	if r.status == 0 && status >= 200 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *resposta) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

// Unwrap e usado pelo http.ResponseController.
func (r *resposta) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (m *Metricas) comecou() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.andamento++
}

func (m *Metricas) terminou(rota string, status int, d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.andamento--
	m.totais[rotaStatus{rota, status}]++
	m.somas[rota] += d
}

// Medir conta os pedidos que passam para proximo.
func (m *Metricas) Medir(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.comecou()
		inicio := m.agora()
		resp := &resposta{ResponseWriter: w}
		terminou := false
		defer func() {
			status := cmp.Or(resp.status, http.StatusOK)
			if !terminou {
				status = http.StatusInternalServerError
			}
			m.terminou(cmp.Or(r.Pattern, "outras"), status, m.agora().Sub(inicio))
		}()
		proximo.ServeHTTP(resp, r)
		terminou = true
	})
}

var escapar = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

func (m *Metricas) texto() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var b strings.Builder
	fmt.Fprintf(&b, "pedidos_em_andamento %d\n", m.andamento)
	chaves := slices.SortedFunc(maps.Keys(m.totais), func(a, b rotaStatus) int {
		return cmp.Or(cmp.Compare(a.rota, b.rota), cmp.Compare(a.status, b.status))
	})
	for _, c := range chaves {
		fmt.Fprintf(&b, "pedidos_total{rota=\"%s\",status=\"%d\"} %d\n", escapar.Replace(c.rota), c.status, m.totais[c])
	}
	for _, rota := range slices.Sorted(maps.Keys(m.somas)) {
		fmt.Fprintf(&b, "pedidos_segundos_soma{rota=\"%s\"} %s\n", escapar.Replace(rota), strconv.FormatFloat(m.somas[rota].Seconds(), 'g', -1, 64))
	}
	return b.String()
}

// ServeHTTP mostra os numeros, no formato do Prometheus.
func (m *Metricas) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprint(w, m.texto())
}
