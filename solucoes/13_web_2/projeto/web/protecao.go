package web

import (
	"errors"
	"log"
	"net/http"
	"runtime/debug"
	"sync"
	"time"
)

func recuperar(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			e := recover()
			if e == nil {
				return
			}
			if e == http.ErrAbortHandler {
				panic(e)
			}
			log.Printf("panic em %s %s: %v\n%s", r.Method, r.URL.Path, e, debug.Stack())
			http.Error(w, "erro interno", http.StatusInternalServerError)
		}()
		h.ServeHTTP(w, r)
	})
}

func proteger(https bool, h http.Handler) http.Handler {
	h = http.NewCrossOriginProtection().Handler(h)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := w.Header()
		c.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Referrer-Policy", "same-origin")
		if https {
			c.Set("Strict-Transport-Security", "max-age=31536000")
		}
		h.ServeHTTP(w, r)
	})
}

func limitarCorpo(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, corpoMaximo)
		var grande *http.MaxBytesError
		if err := r.ParseForm(); errors.As(err, &grande) {
			http.Error(w, "o pedido e grande demais", http.StatusRequestEntityTooLarge)
			return
		} else if err != nil {
			http.Error(w, "formulario invalido", http.StatusBadRequest)
			return
		}
		h.ServeHTTP(w, r)
	})
}

const (
	falhasPermitidas = 5
	esperaTranca     = time.Minute
	paresMaximo      = 10_000
)

type par struct{ nome, ip string }

type falhas struct {
	quantas int
	ate     time.Time
}

// tranca faz esperar quem erra a senha muitas vezes seguidas.
type tranca struct {
	agora func() time.Time

	mu    sync.Mutex
	pares map[par]falhas // protegido por mu
}

func novaTranca(agora func() time.Time) *tranca {
	return &tranca{agora: agora, pares: make(map[par]falhas)}
}

func (t *tranca) espera(nome, ip string) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	return max(t.pares[par{nome, ip}].ate.Sub(t.agora()), 0)
}

func (t *tranca) falhou(nome, ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.pares) >= paresMaximo {
		clear(t.pares) // simples, e raro: a memoria nao cresce sem fim
	}
	f := t.pares[par{nome, ip}]
	if f.quantas++; f.quantas >= falhasPermitidas {
		f.ate = t.agora().Add(esperaTranca)
	}
	t.pares[par{nome, ip}] = f
}

func (t *tranca) acertou(nome, ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.pares, par{nome, ip})
}
