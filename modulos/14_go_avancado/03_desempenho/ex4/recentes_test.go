package recentes

import (
	"fmt"
	"sync"
	"testing"
)

func TestCache(t *testing.T) {
	c := Novo[string, int](3)
	ver := func(quando, certo string) {
		t.Helper()
		if s := fmt.Sprint(c.Chaves(), c.Tamanho()); s != certo {
			t.Errorf("%s, Chaves e Tamanho deram %s; o certo e %s", quando, s, certo)
		}
	}
	ver("no comeco", "[] 0")
	c.Por("a", 1)
	c.Por("b", 2)
	c.Por("c", 3)
	ver("com tres", "[c b a] 3")
	if v, ok := c.Buscar("a"); v != 1 || !ok {
		t.Errorf("Buscar(a) devolveu %d e %v", v, ok)
	}
	ver("depois de Buscar(a)", "[a c b] 3")
	c.Por("d", 4)
	ver("depois de Por(d)", "[d a c] 3")
	if v, ok := c.Buscar("b"); v != 0 || ok {
		t.Errorf("Buscar(b), que foi esquecida, devolveu %d e %v", v, ok)
	}
	c.Por("c", 33)
	ver("depois de trocar c", "[c d a] 3")
	if v, _ := c.Buscar("c"); v != 33 {
		t.Errorf("depois da troca, Buscar(c) devolveu %d", v)
	}
	if !c.Remover("d") || c.Remover("d") {
		t.Errorf("Remover(d) duas vezes devia dar true e depois false")
	}
	ver("depois de Remover(d)", "[c a] 2")
	c.Remover("a")
	c.Remover("c")
	ver("depois de remover tudo", "[] 0")
	c.Por("x", 1)
	ver("com um de novo", "[x] 1")

	um := Novo[int, int](1)
	um.Por(1, 1)
	um.Por(2, 2)
	if s := fmt.Sprint(um.Chaves()); s != "[2]" {
		t.Errorf("com maximo 1, as chaves sao %s; o certo e [2]", s)
	}
}

func TestCusto(t *testing.T) {
	medir := func(n int) float64 {
		c := Novo[int, int](n)
		for i := range n {
			c.Por(i, i)
		}
		if a := testing.AllocsPerRun(100, func() { c.Buscar(n / 2) }); a > 0 {
			t.Errorf("Buscar faz %.0f alocacoes", a)
		}
		i := 0
		r := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				i++
				c.Por(i%(2*n), i)
				c.Buscar(n/2 + i%10)
			}
		})
		return float64(r.NsPerOp())
	}
	if poucos, muitos := medir(100), medir(50_000); muitos > 15*poucos {
		t.Errorf("com 100 itens, cada uso leva %.0f ns; com 50 mil, %.0f ns", poucos, muitos)
	}
}

func TestJuntos(t *testing.T) {
	c := Novo[int, int](10)
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			for j := range 100 {
				k := (i + j) % 20
				c.Por(k, k)
				if v, ok := c.Buscar(k); ok && v != k {
					t.Errorf("Buscar(%d) devolveu %d", k, v)
				}
				if j%10 == 0 {
					c.Remover(k)
					c.Chaves()
				}
			}
		})
	}
	wg.Wait()
	if n := c.Tamanho(); n > 10 || n != len(c.Chaves()) {
		t.Errorf("no fim, o Tamanho e %d, com %d chaves", n, len(c.Chaves()))
	}
}
