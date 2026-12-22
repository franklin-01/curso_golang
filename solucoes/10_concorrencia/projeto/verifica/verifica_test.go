package verifica_test

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"exemplo.com/verificar/verifica"
)

// rede e um duble: cada endereco tem um comportamento.
type rede struct {
	demora  time.Duration
	agora   atomic.Int64
	estouro atomic.Bool // houve mais de limite buscas juntas
	limite  int64
}

func (r *rede) Buscar(ctx context.Context, url string) (int, error) {
	if r.agora.Add(1) > r.limite {
		r.estouro.Store(true)
	}
	defer r.agora.Add(-1)
	switch url {
	case "travado":
		<-ctx.Done()
		return 0, ctx.Err()
	case "fora":
		return 0, errors.New("connection refused")
	case "sumiu":
		return 404, nil
	}
	time.Sleep(r.demora)
	return 200, nil
}

func todos(r *rede, n int, urls ...string) []verifica.Resultado {
	return verifica.Todos(context.Background(), r, urls, n, 100*time.Millisecond)
}

func TestOrdem(t *testing.T) {
	urls := []string{"a", "sumiu", "b", "c"}
	var vieram []string
	for _, r := range todos(&rede{limite: 9}, 3, urls...) {
		vieram = append(vieram, r.URL)
	}
	if !slices.Equal(vieram, urls) {
		t.Errorf("a ordem foi %q; esperado %q", vieram, urls)
	}
}

func TestOK(t *testing.T) {
	for status, esperado := range map[int]bool{199: false, 200: true, 299: true, 300: false, 404: false, 500: false} {
		if r := (verifica.Resultado{Status: status}); r.OK() != esperado {
			t.Errorf("com o status %d, OK() = %v; esperado %v", status, r.OK(), esperado)
		}
	}
}

func TestSemConexao(t *testing.T) {
	if r := todos(&rede{limite: 9}, 1, "fora")[0]; r.Erro != "sem conexao" || r.Status != 0 || r.OK() {
		t.Errorf("veio %+v; esperado sem conexao", r)
	}
}

func TestPrazo(t *testing.T) {
	inicio := time.Now()
	if r := todos(&rede{limite: 9}, 1, "travado")[0]; r.Erro != "prazo esgotado" {
		t.Errorf("o erro foi %q; esperado \"prazo esgotado\"", r.Erro)
	}
	if d := time.Since(inicio); d > time.Second {
		t.Errorf("um prazo de 100ms levou %v", d)
	}
}

func TestLimite(t *testing.T) {
	r := &rede{limite: 3, demora: 30 * time.Millisecond}
	inicio := time.Now()
	todos(r, 3, "a", "b", "c", "d", "e", "f", "g", "h", "i")
	if r.estouro.Load() {
		t.Error("houve mais de 3 buscas ao mesmo tempo")
	}
	if d := time.Since(inicio); d > 230*time.Millisecond {
		t.Errorf("levou %v; em fila seriam 270ms, e com 3 juntas, 90ms", d)
	}
}

func TestCancelado(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	for _, r := range verifica.Todos(ctx, &rede{limite: 9}, []string{"travado", "a"}, 1, time.Minute) {
		if r.Erro != "cancelado" {
			t.Errorf("%s: o erro foi %q; esperado \"cancelado\"", r.URL, r.Erro)
		}
	}
}
