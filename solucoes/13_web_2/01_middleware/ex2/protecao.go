// Package protecao identifica os pedidos e sobrevive aos panics.
package protecao

import (
	"context"
	"log"
	"net/http"
	"runtime/debug"
)

type chave int

const chaveID chave = 0

// ID devolve o numero do pedido, ou "".
func ID(ctx context.Context) string {
	id, _ := ctx.Value(chaveID).(string)
	return id
}

// ComID da um numero a cada pedido.
func ComID(novo func() string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := novo()
		w.Header().Set("X-Request-ID", id)
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), chaveID, id)))
	})
}

type gravador struct {
	http.ResponseWriter
	comecou bool
}

func (g *gravador) WriteHeader(status int) {
	g.comecou = true
	g.ResponseWriter.WriteHeader(status)
}

func (g *gravador) Write(b []byte) (int, error) {
	g.comecou = true
	return g.ResponseWriter.Write(b)
}

func (g *gravador) Unwrap() http.ResponseWriter { return g.ResponseWriter }

// Recuperar troca um panic por um erro 500.
func Recuperar(registro *log.Logger, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g := &gravador{ResponseWriter: w}
		defer func() {
			e := recover()
			if e == nil {
				return
			}
			if e == http.ErrAbortHandler {
				panic(e)
			}
			id := ID(r.Context())
			registro.Printf("panic no pedido %s: %v\n%s", id, e, debug.Stack())
			if !g.comecou {
				http.Error(w, "erro interno (pedido "+id+")", http.StatusInternalServerError)
			}
		}()
		h.ServeHTTP(g, r)
	})
}
