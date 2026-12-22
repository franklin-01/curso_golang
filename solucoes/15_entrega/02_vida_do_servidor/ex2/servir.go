// Package servir atende pedidos ate um contexto ser cancelado.
package servir

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Servir atende em l. Depois que ctx e cancelado, espera ate prazo pelos
// pedidos em andamento.
func Servir(ctx context.Context, l net.Listener, h http.Handler, prazo time.Duration) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
	}
	erros := make(chan error, 1)
	go func() { erros <- srv.Serve(l) }()
	select {
	case err := <-erros:
		return err
	case <-ctx.Done():
	}
	limite, cancel := context.WithTimeout(context.Background(), prazo)
	defer cancel()
	if err := srv.Shutdown(limite); err != nil {
		return errors.Join(err, srv.Close())
	}
	if err := <-erros; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
