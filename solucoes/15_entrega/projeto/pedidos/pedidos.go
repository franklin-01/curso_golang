// Package pedidos registra o que acontece em cada pedido.
package pedidos

import (
	"context"
	"crypto/rand"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type chave struct{}

// Logger devolve o registro do pedido.
func Logger(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(chave{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}

// resposta anota o status e os bytes escritos.
type resposta struct {
	http.ResponseWriter
	status, bytes int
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
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// Unwrap e usado pelo http.ResponseController.
func (r *resposta) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func codigoValido(s string) bool {
	estranho := func(c rune) bool {
		return !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '_')
	}
	return len(s) >= 1 && len(s) <= 64 && !strings.ContainsFunc(s, estranho)
}

// servir transforma um panic em um erro 500.
func servir(l *slog.Logger, h http.Handler, w *resposta, r *http.Request) {
	defer func() {
		v := recover()
		if v == nil {
			return
		}
		if v == http.ErrAbortHandler {
			panic(v)
		}
		l.Error("panic", "valor", v)
		if w.status == 0 {
			http.Error(w, "erro interno", http.StatusInternalServerError)
		}
	}()
	h.ServeHTTP(w, r)
}

// Registrar escreve uma linha por pedido em l.
func Registrar(l *slog.Logger, proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		codigo := r.Header.Get("X-Request-ID")
		if !codigoValido(codigo) {
			codigo = rand.Text()
		}
		w.Header().Set("X-Request-ID", codigo)
		doPedido := l.With("pedido", codigo)
		r = r.WithContext(context.WithValue(r.Context(), chave{}, doPedido))
		resp := &resposta{ResponseWriter: w}
		servir(doPedido, proximo, resp, r)
		if resp.status == 0 {
			resp.status = http.StatusOK
		}
		nivel := slog.LevelInfo
		if resp.status >= 500 {
			nivel = slog.LevelError
		}
		doPedido.Log(r.Context(), nivel, "pedido", "metodo", r.Method, "rota", r.Pattern, "caminho", r.URL.Path,
			"status", resp.status, "bytes", resp.bytes, "ms", time.Since(inicio).Milliseconds())
	})
}
