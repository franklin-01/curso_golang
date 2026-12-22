package palavras_test

import (
	"fmt"
	"strings"
	"testing"

	"palavras"
)

func ExampleCapitalizar() {
	fmt.Println(palavras.Capitalizar("bom dia, érica"))
	// Output: Bom Dia, Érica
}

func BenchmarkCapitalizar(b *testing.B) {
	texto := strings.Repeat("uma frase comum ", 100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		palavras.Capitalizar(texto)
	}
}

func FuzzCapitalizar(f *testing.F) {
	f.Add("bom dia")
	f.Add("  é ")
	f.Fuzz(func(t *testing.T, s string) {
		uma := palavras.Capitalizar(s)
		if duas := palavras.Capitalizar(uma); duas != uma {
			t.Errorf("capitalizar duas vezes mudou %q para %q", uma, duas)
		}
	})
}
