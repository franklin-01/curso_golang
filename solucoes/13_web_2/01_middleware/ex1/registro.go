// Package registro anota os pedidos de um servidor.
package registro

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type gravador struct {
	http.ResponseWriter
	status  int
	tamanho int
}

func (g *gravador) WriteHeader(status int) {
	if g.status == 0 {
		g.status = status
	}
	g.ResponseWriter.WriteHeader(status)
}

func (g *gravador) Write(b []byte) (int, error) {
	if g.status == 0 {
		g.status = http.StatusOK
	}
	n, err := g.ResponseWriter.Write(b)
	g.tamanho += n
	return n, err
}

func (g *gravador) Unwrap() http.ResponseWriter { return g.ResponseWriter }

// Registrar escreve em saida uma linha por pedido atendido por h.
func Registrar(saida io.Writer, agora func() time.Time, h http.Handler) http.Handler {
	var mu sync.Mutex
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := agora()
		g := &gravador{ResponseWriter: w}
		h.ServeHTTP(g, r)
		if g.status == 0 {
			g.status = http.StatusOK
		}
		tempo := agora().Sub(inicio).Round(time.Millisecond)
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(saida, "%s %s %d %d bytes %v\n", r.Method, r.URL.RequestURI(), g.status, g.tamanho, tempo)
	})
}
