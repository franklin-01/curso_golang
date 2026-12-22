// Package registro anota os pedidos de um servidor.
package registro

import (
	"io"
	"net/http"
	"time"
)

type gravador struct {
	http.ResponseWriter
	status  int
	tamanho int
}

// complete: WriteHeader, Write e Unwrap

// Registrar escreve em saida uma linha por pedido atendido por h.
func Registrar(saida io.Writer, agora func() time.Time, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// complete
		h.ServeHTTP(w, r)
	})
}
