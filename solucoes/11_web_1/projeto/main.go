// O programa mural serve um mural de recados.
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

	"exemplo.com/mural/mural"
	"exemplo.com/mural/web"
)

func executar(porta int, arquivo string) error {
	a, err := mural.Abrir(arquivo)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              fmt.Sprintf("localhost:%d", porta),
		Handler:           web.Novo(a, time.Now),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	erros := make(chan error, 1)
	go func() { erros <- srv.ListenAndServe() }()
	fmt.Println("Mural em http://" + srv.Addr)

	select {
	case err := <-erros:
		return err // a porta esta ocupada, por exemplo
	case <-ctx.Done():
	}
	stop() // um segundo Ctrl+C mata o programa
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
	arquivo := flag.String("arquivo", "mural.json", "onde guardar os recados")
	flag.Parse()
	if err := executar(*porta, *arquivo); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
