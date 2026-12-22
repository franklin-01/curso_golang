package servir

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func comecar(t *testing.T, prazo time.Duration, h http.HandlerFunc) (url string, l net.Listener, cancelar func(), fim chan error) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	fim = make(chan error, 1)
	go func() { fim <- Servir(ctx, l, h, prazo) }()
	return "http://" + l.Addr().String(), l, cancel, fim
}

func esperar(t *testing.T, fim chan error) error {
	t.Helper()
	select {
	case err := <-fim:
		return err
	case <-time.After(3 * time.Second):
		t.Fatal("Servir nao voltou em 3 segundos")
		return nil
	}
}

func TestTermina(t *testing.T) {
	entrou, cancelado := make(chan bool, 1), make(chan bool, 1)
	url, _, cancelar, fim := comecar(t, 2*time.Second, func(w http.ResponseWriter, r *http.Request) {
		entrou <- true
		select {
		case <-r.Context().Done():
			cancelado <- true
		case <-time.After(300 * time.Millisecond):
		}
		io.WriteString(w, "inteira")
	})
	resposta := make(chan string, 1)
	go func() {
		resp, err := http.Get(url)
		if err != nil {
			resposta <- err.Error()
			return
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		resposta <- string(b)
	}()
	<-entrou
	cancelar()
	time.Sleep(100 * time.Millisecond)
	if _, err := http.Get(url); err == nil {
		t.Errorf("depois do cancelamento, um pedido novo foi aceito")
	}
	select {
	case err := <-fim:
		t.Errorf("Servir voltou, com %v, antes de o pedido terminar", err)
		fim <- err
	default:
	}
	if err := esperar(t, fim); err != nil {
		t.Errorf("Servir devolveu %v; o certo e nil", err)
	}
	if s := <-resposta; s != "inteira" || len(cancelado) > 0 {
		t.Errorf("o pedido em andamento recebeu %q, e o contexto dele foi cancelado = %v", s, len(cancelado) > 0)
	}
}

func TestPassaDoPrazo(t *testing.T) {
	entrou, cortado := make(chan bool, 1), make(chan bool, 1)
	url, _, cancelar, fim := comecar(t, 100*time.Millisecond, func(w http.ResponseWriter, r *http.Request) {
		entrou <- true
		<-r.Context().Done()
		cortado <- true
	})
	go http.Get(url)
	<-entrou
	cancelar()
	if err := esperar(t, fim); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Servir devolveu %v; o certo e context.DeadlineExceeded", err)
	}
	select {
	case <-cortado:
	case <-time.After(time.Second):
		t.Errorf("o pedido que passou do prazo nao foi cortado")
	}
}

func TestFalha(t *testing.T) {
	_, l, _, fim := comecar(t, time.Second, func(http.ResponseWriter, *http.Request) {})
	time.Sleep(50 * time.Millisecond)
	l.Close()
	if err := esperar(t, fim); err == nil {
		t.Errorf("com l fechado, Servir devolveu nil")
	}
}
