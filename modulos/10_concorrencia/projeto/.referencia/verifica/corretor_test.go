package verifica_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"exemplo.com/verificar/verifica"
)

const ms = time.Millisecond

type rede struct{ agora, maior, visitas atomic.Int64 }

func (r *rede) Buscar(ctx context.Context, url string) (int, error) {
	r.visitas.Add(1)
	a := r.agora.Add(1)
	defer r.agora.Add(-1)
	for m := r.maior.Load(); a > m && !r.maior.CompareAndSwap(m, a); m = r.maior.Load() {
	}
	if strings.HasPrefix(url, "lento") {
		<-ctx.Done()
		return 0, fmt.Errorf("get: %w", ctx.Err())
	}
	time.Sleep(20 * ms)
	switch url {
	case "404":
		return 404, nil
	case "fora":
		return 0, errors.New("connection refused")
	}
	return 204, nil
}

func resumo(rs []verifica.Resultado) string {
	var s []string
	for _, r := range rs {
		s = append(s, fmt.Sprintf("%s %d %q %v", r.URL, r.Status, r.Erro, r.OK()))
	}
	return strings.Join(s, "\n")
}

func TestCorretor(t *testing.T) {
	b := &rede{}
	rs := verifica.Todos(context.Background(), b, []string{"lento", "a", "404", "fora", "b", "c"}, 2, 100*ms)
	certo := `lento 0 "prazo esgotado" false
a 204 "" true
404 404 "" false
fora 0 "sem conexao" false
b 204 "" true
c 204 "" true`
	if r := resumo(rs); r != certo {
		t.Fatalf("os resultados foram:\n%s\no certo e:\n%s", r, certo)
	}
	if b.maior.Load() != 2 {
		t.Errorf("houve ate %d buscas ao mesmo tempo; o certo e 2", b.maior.Load())
	}
	if rs[0].MS < 80 || rs[0].MS > 2000 || rs[1].MS < 15 {
		t.Errorf("os tempos foram %d e %d ms; o certo e perto de 100 e 20", rs[0].MS, rs[1].MS)
	}
	if (verifica.Resultado{Status: 300}).OK() || (verifica.Resultado{Status: 199}).OK() || !(verifica.Resultado{Status: 299}).OK() {
		t.Errorf("OK vale para status de 200 a 299")
	}
	if rs := verifica.Todos(context.Background(), b, []string{"a"}, 0, time.Second); len(rs) != 1 || !rs[0].OK() {
		t.Errorf("com n = 0, o resultado foi %v", rs)
	}
}

func TestCorretorCancelado(t *testing.T) {
	b := &rede{}
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(100*ms, cancel)
	inicio := time.Now()
	rs := verifica.Todos(ctx, b, []string{"a", "lento1", "lento2", "b", "c"}, 2, time.Minute)
	certo := `a 204 "" true
lento1 0 "cancelado" false
lento2 0 "cancelado" false
b 0 "cancelado" false
c 0 "cancelado" false`
	if r := resumo(rs); r != certo {
		t.Errorf("com o cancelamento, os resultados foram:\n%s\no certo e:\n%s", r, certo)
	}
	if b.visitas.Load() != 3 {
		t.Errorf("houve %d buscas; depois do cancelamento, nenhuma deve comecar", b.visitas.Load())
	}
	if time.Since(inicio) > 2*time.Second {
		t.Errorf("o cancelamento nao interrompeu as buscas")
	}
}
