package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

func executar(ctx context.Context) error {
	var encerrando atomic.Bool
	mux := http.NewServeMux()
	mux.HandleFunc("GET /vivo", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "ok") })
	mux.HandleFunc("GET /pronto", func(w http.ResponseWriter, r *http.Request) {
		if encerrando.Load() {
			http.Error(w, "encerrando", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /lento", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(4 * time.Second)
		fmt.Fprintln(w, "terminei com calma")
	})

	l, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	erros := make(chan error, 1)
	go func() { erros <- srv.Serve(l) }()
	slog.Info("no ar", "endereco", l.Addr())

	fundo, pararFundo := context.WithCancel(context.Background())
	defer pararFundo()
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-fundo.Done():
				slog.Info("tarefa de fundo terminou")
				return
			case hora := <-time.Tick(10 * time.Second):
				slog.Info("faxina", "hora", hora.Format(time.TimeOnly))
			}
		}
	})

	select {
	case err := <-erros:
		return err
	case <-ctx.Done():
	}
	slog.Info("encerrando")
	encerrando.Store(true)
	prazo, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = srv.Shutdown(prazo)
	if err != nil {
		err = errors.Join(err, srv.Close())
	}
	pararFundo()
	wg.Wait()
	return err
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop) // um segundo Ctrl+C para na hora
	if err := executar(ctx); err != nil {
		slog.Error("terminou com erro", "erro", err)
		os.Exit(1)
	}
	slog.Info("ate logo")
}
