// O programa servidor atende a API de tarefas.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"exemplo.com/tarefas/api"
	"exemplo.com/tarefas/banco"
)

func executar(porta int, arquivo string) error {
	b, err := banco.Abrir(arquivo)
	if err != nil {
		return err
	}
	defer b.Fechar()
	srv := &http.Server{
		Addr:              fmt.Sprintf("localhost:%d", porta),
		Handler:           api.Nova(b),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	erros := make(chan error, 1)
	go func() { erros <- srv.ListenAndServe() }()
	fmt.Println("API em http://" + srv.Addr + "/tarefas")
	select {
	case err := <-erros:
		return err
	case <-ctx.Done():
	}
	stop()
	prazo, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(prazo); err != nil {
		return err
	}
	if err := <-erros; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	fmt.Println("Encerrado")
	return nil
}

func main() {
	porta := flag.Int("porta", 8080, "porta do servidor")
	arquivo := flag.String("banco", "tarefas.db", "arquivo do banco")
	flag.Parse()
	if err := executar(*porta, *arquivo); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
