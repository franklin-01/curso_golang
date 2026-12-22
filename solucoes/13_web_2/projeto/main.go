// O programa mural serve um mural de recados com contas.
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

	"golang.org/x/crypto/bcrypt"

	"exemplo.com/mural/banco"
	"exemplo.com/mural/web"
)

func servir(porta int, h http.Handler) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("localhost:%d", porta),
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	erros := make(chan error, 1)
	go func() { erros <- srv.ListenAndServe() }()
	fmt.Println("Mural em http://" + srv.Addr)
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

func executar(porta int, arquivo, admin string, https bool) error {
	b, err := banco.Abrir(arquivo, time.Now)
	if err != nil {
		return err
	}
	defer b.Fechar()
	if admin != "" {
		if err := b.TornarAdmin(context.Background(), admin); err != nil {
			return err
		}
		fmt.Println(admin, "agora administra o mural")
		return nil
	}
	h, err := web.Novo(b, web.Config{Custo: bcrypt.DefaultCost, HTTPS: https, Agora: time.Now})
	if err != nil {
		return err
	}
	return servir(porta, h)
}

func main() {
	porta := flag.Int("porta", 8080, "porta do servidor")
	arquivo := flag.String("banco", "mural.db", "arquivo do banco")
	admin := flag.String("admin", "", "torna esta conta administradora, e termina")
	https := flag.Bool("https", false, "o site e visitado por HTTPS")
	flag.Parse()
	if err := executar(*porta, *arquivo, *admin, *https); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
