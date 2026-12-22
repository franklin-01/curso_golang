package recibo

import (
	"fmt"
	"strings"
	"testing"
)

func itens(n int) []Item {
	lista := make([]Item, n)
	for i := range lista {
		lista[i] = Item{fmt.Sprintf("produto %d é", i), i%50 + 1, i * 7}
	}
	return lista
}

func TestRecibo(t *testing.T) {
	certo := "1. cafe: 2 x R$ 15,90 = R$ 31,80\n2. pao: 10 x R$ 0,05 = R$ 0,50\n3. tv: 1 x R$ 1999,00 = R$ 1999,00\ntotal: R$ 2031,30\n"
	if s := Recibo([]Item{{"cafe", 2, 1590}, {"pao", 10, 5}, {"tv", 1, 199900}}); s != certo {
		t.Errorf("o recibo foi\n%s\no certo e\n%s", s, certo)
	}
	if s := Recibo(nil); s != "total: R$ 0,00\n" {
		t.Errorf("sem itens, o recibo foi %q", s)
	}
	total, linhas := 0, ""
	for i, it := range itens(300) {
		p, sub := it.Preco, it.Preco*it.Quant
		total += sub
		linhas += fmt.Sprintf("%d. %s: %d x R$ %d,%02d = R$ %d,%02d\n", i+1, it.Nome, it.Quant, p/100, p%100, sub/100, sub%100)
	}
	linhas += fmt.Sprintf("total: R$ %d,%02d\n", total/100, total%100)
	if s := Recibo(itens(300)); s != linhas {
		t.Errorf("com 300 itens, o recibo mudou")
	}
}

func TestAlocacoes(t *testing.T) {
	longo := itens(1000)
	longo[5].Nome = strings.Repeat("nome comprido ", 1000)
	for _, lista := range [][]Item{itens(3), itens(1000), longo} {
		if n := testing.AllocsPerRun(20, func() { Recibo(lista) }); n > 2 {
			t.Errorf("com %d itens, foram %.0f alocacoes; o maximo e 2", len(lista), n)
		}
	}
}

func BenchmarkRecibo(b *testing.B) {
	lista := itens(1000)
	for b.Loop() {
		Recibo(lista)
	}
}
