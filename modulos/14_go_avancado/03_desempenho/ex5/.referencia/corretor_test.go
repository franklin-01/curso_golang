package medicoes_test

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"medicoes"
)

func simples(texto string) []medicoes.Cidade {
	m := make(map[string]*medicoes.Cidade)
	sc := bufio.NewScanner(strings.NewReader(texto))
	for sc.Scan() {
		partes := strings.Split(sc.Text(), ";")
		f, _ := strconv.ParseFloat(partes[1], 64)
		n := int(f*10+1000.5) - 1000
		c := m[partes[0]]
		if c == nil {
			c = &medicoes.Cidade{Nome: partes[0], Min: n, Max: n}
			m[partes[0]] = c
		}
		c.Min, c.Max, c.Soma, c.Quantas = min(c.Min, n), max(c.Max, n), c.Soma+int64(n), c.Quantas+1
	}
	var lista []medicoes.Cidade
	for _, c := range m {
		lista = append(lista, *c)
	}
	slices.SortFunc(lista, func(a, b medicoes.Cidade) int { return strings.Compare(a.Nome, b.Nome) })
	return lista
}

func gerar(linhas int) string {
	sorte := rand.New(rand.NewPCG(3, 4))
	var b strings.Builder
	for range linhas {
		n := sorte.IntN(1999) - 999
		sinal := ""
		if n < 0 {
			sinal, n = "-", -n
		}
		fmt.Fprintf(&b, "Cidade ã%d;%s%d.%d\n", sorte.IntN(400), sinal, n/10, n%10)
	}
	return b.String()
}

func TestCorretor(t *testing.T) {
	pouco := gerar(40)
	for _, texto := range []string{pouco, strings.TrimSuffix(pouco, "\n"), "a;0.0\n", "a;-0.5", "b;99.9\na;-99.9\nb;1.0\n"} {
		certo := simples(texto)
		for partes := 1; partes <= 70; partes++ {
			lista, err := medicoes.Processar(strings.NewReader(texto), int64(len(texto)), partes)
			if err != nil || !reflect.DeepEqual(lista, certo) {
				t.Fatalf("com %d partes e %d linhas, Processar deu %.300v e %v; o certo e %.300v", partes, strings.Count(texto, "\n"), lista, err, certo)
			}
		}
	}
	if lista, err := medicoes.Processar(strings.NewReader(""), 0, 3); len(lista) != 0 || err != nil {
		t.Errorf("de um arquivo vazio, veio %v e %v", lista, err)
	}
	for _, ruim := range []string{"sem separador", ";1.0", "a;", "a;1", "a;1.", "a;.5", "a;1.23", "a;x.5", "a;1.x", "a;--1.0", "a;100.0", "a;+1.0", "a;-.5", "a;1,5", "a; 1.0", "a;-"} {
		texto := "x;1.0\n" + ruim + "\ny;2.0\n"
		if _, err := medicoes.Processar(strings.NewReader(texto), int64(len(texto)), 2); err == nil || !strings.Contains(err.Error(), ruim) {
			t.Errorf("com a linha %q, o erro foi %v", ruim, err)
		}
	}
	if _, err := medicoes.Processar(strings.NewReader("x;1.0\n\ny;2.0\n"), 13, 2); err == nil {
		t.Errorf("uma linha vazia nao deu erro")
	}
}

func TestCorretorVelocidade(t *testing.T) {
	texto := gerar(400_000)
	var certo, lista []medicoes.Cidade
	medir := func(f func()) time.Duration {
		menor := time.Hour
		for range 3 {
			inicio := time.Now()
			f()
			menor = min(menor, time.Since(inicio))
		}
		return menor
	}
	antes := medir(func() { certo = simples(texto) })
	agora := medir(func() {
		lista, _ = medicoes.Processar(strings.NewReader(texto), int64(len(texto)), runtime.GOMAXPROCS(0))
	})
	if !reflect.DeepEqual(lista, certo) {
		t.Errorf("com 400 mil linhas, o resultado esta errado")
	}
	if agora*2 > antes {
		t.Errorf("a versao simples leva %v, e a sua, %v: precisa ser pelo menos 2 vezes mais rapida", antes, agora)
	}
}
