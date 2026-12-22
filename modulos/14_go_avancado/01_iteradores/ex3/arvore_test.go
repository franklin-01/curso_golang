package arvore

import (
	"fmt"
	"iter"
	"math/rand/v2"
	"testing"
)

func texto[K, V any](s iter.Seq2[K, V], maximo int) string {
	r, n := "", 0
	for k, v := range s {
		if n++; n > maximo {
			break
		}
		r += fmt.Sprint(k, "=", v, " ")
	}
	return r
}

func TestMapa(t *testing.T) {
	var m Mapa[string, int]
	if _, ok := m.Buscar("a"); ok || m.Tamanho() != 0 || texto(m.All(), 9) != "" {
		t.Errorf("o mapa zero nao esta vazio")
	}
	for i, k := range []string{"f", "b", "k", "d", "h", "z"} {
		m.Por(k, i)
	}
	m.Por("d", 33)
	if v, ok := m.Buscar("d"); v != 33 || !ok || m.Tamanho() != 6 {
		t.Errorf("Buscar(d) devolveu %d e %v, com Tamanho %d; o certo e 33, true e 6", v, ok, m.Tamanho())
	}
	if v, ok := m.Buscar("e"); v != 0 || ok {
		t.Errorf("Buscar(e) devolveu %d e %v", v, ok)
	}
	for _, c := range []struct {
		nome   string
		s      iter.Seq2[string, int]
		maximo int
		certo  string
	}{
		{"All", m.All(), 99, "b=1 d=33 f=0 h=4 k=2 z=5 "},
		{"All de novo", m.All(), 99, "b=1 d=33 f=0 h=4 k=2 z=5 "},
		{"All com break depois de 1", m.All(), 1, "b=1 "},
		{"All com break depois de 4", m.All(), 4, "b=1 d=33 f=0 h=4 "},
		{"Intervalo(d, k)", m.Intervalo("d", "k"), 99, "d=33 f=0 h=4 k=2 "},
		{"Intervalo(c, g)", m.Intervalo("c", "g"), 99, "d=33 f=0 "},
		{"Intervalo(k, d)", m.Intervalo("k", "d"), 99, ""},
		{"Intervalo com break", m.Intervalo("a", "zz"), 2, "b=1 d=33 "},
	} {
		if s := texto(c.s, c.maximo); s != c.certo {
			t.Errorf("%s deu %q; o certo e %q", c.nome, s, c.certo)
		}
	}
}

// Contar as comparacoes seria o ideal; aqui, o tempo basta: visitar
// tudo a cada intervalo custaria mil vezes mais.
func TestIntervaloNaoVisitaTudo(t *testing.T) {
	var m Mapa[int, int]
	for _, k := range rand.New(rand.NewPCG(1, 2)).Perm(200_000) {
		m.Por(k, k)
	}
	medir := func(f func()) float64 {
		r := testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				f()
			}
		})
		return float64(r.NsPerOp())
	}
	contar := func(s iter.Seq2[int, int], certo int) func() {
		return func() {
			n := 0
			for range s {
				n++
			}
			if n != certo {
				t.Fatalf("o intervalo tem %d chaves; o certo e %d", n, certo)
			}
		}
	}
	tudo, um := medir(contar(m.All(), 200_000)), medir(contar(m.Intervalo(5000, 5009), 10))
	if um > tudo/50 {
		t.Errorf("Intervalo com 10 chaves levou %.0f ns, e All, com 200 mil, %.0f: ele visita ramos demais", um, tudo)
	}
}
