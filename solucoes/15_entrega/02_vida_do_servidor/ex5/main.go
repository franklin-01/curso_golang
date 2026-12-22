// O programa avisos recebe avisos pela web e os envia depois.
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
	"strconv"
	"syscall"
	"time"
)

const prazoDosPedidos = 10 * time.Second

type config struct {
	endereco, arquivo string
	demora, espera    time.Duration
	fila              int
}

func carregar(buscar func(string) string) (config, error) {
	ler := func(nome, padrao string) string {
		if v := buscar(nome); v != "" {
			return v
		}
		return padrao
	}
	var erros []error
	duracao := func(nome, padrao string) time.Duration {
		d, err := time.ParseDuration(ler(nome, padrao))
		if err != nil || d < 0 {
			erros = append(erros, fmt.Errorf("%s: use uma duracao, como 2s", nome))
		}
		return d
	}
	c := config{
		endereco: ler("AVISOS_ENDERECO", "localhost:8080"),
		arquivo:  ler("AVISOS_ARQUIVO", ""),
		demora:   duracao("AVISOS_DEMORA", "100ms"),
		espera:   duracao("AVISOS_ESPERA", "0s"),
	}
	if c.arquivo == "" {
		erros = append(erros, errors.New("AVISOS_ARQUIVO: obrigatoria"))
	}
	var err error
	if c.fila, err = strconv.Atoi(ler("AVISOS_FILA", "100")); err != nil || c.fila < 1 {
		erros = append(erros, errors.New("AVISOS_FILA: use um numero maior que zero"))
	}
	return c, errors.Join(erros...)
}

// executar atende ate ctx ser cancelado, e so volta com a fila vazia.
func executar(ctx context.Context, c config, l net.Listener) (err error) {
	arquivo, err := os.OpenFile(c.arquivo, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, arquivo.Close()) }()

	f := novaFila(arquivo, c.fila, c.demora)
	enviados := make(chan struct{})
	go func() {
		f.enviar()
		close(enviados)
	}()
	defer func() {
		f.fechar() // nenhum handler esta em execucao
		<-enviados
	}()

	api := novaAPI(f)
	srv := &http.Server{Handler: api, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: time.Minute}
	erros := make(chan error, 1)
	go func() { erros <- srv.Serve(l) }()
	slog.Info("no ar", "endereco", l.Addr())
	select {
	case err := <-erros:
		return err
	case <-ctx.Done():
	}
	slog.Info("encerrando", "espera", c.espera)
	api.encerrando.Store(true)
	time.Sleep(c.espera)
	prazo, cancel := context.WithTimeout(context.Background(), prazoDosPedidos)
	defer cancel()
	return srv.Shutdown(prazo)
}

func iniciar() error {
	c, err := carregar(os.Getenv)
	if err != nil {
		return err
	}
	l, err := net.Listen("tcp", c.endereco)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop) // o segundo sinal mata o programa
	return executar(ctx, c, l)
}

func main() {
	if err := iniciar(); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
	slog.Info("terminou")
}
