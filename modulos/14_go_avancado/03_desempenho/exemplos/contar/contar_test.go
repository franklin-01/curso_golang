package contar

import (
	"fmt"
	"strings"
	"testing"
)

func texto() string {
	var b strings.Builder
	for i := range 20_000 {
		fmt.Fprintf(&b, "palavra%d ", i%3000)
	}
	return b.String()
}

var versoes = []struct {
	nome string
	f    func(string) int
}{{"slice", ComSlice}, {"map", ComMap}, {"iterador", ComIterador}}

func TestContar(t *testing.T) {
	for _, v := range versoes {
		if n := v.f(texto()); n != 3000 {
			t.Errorf("%s: %d; esperado 3000", v.nome, n)
		}
	}
}

func BenchmarkContar(b *testing.B) {
	t := texto()
	for _, v := range versoes {
		b.Run(v.nome, func(b *testing.B) {
			for b.Loop() {
				v.f(t)
			}
		})
	}
}
