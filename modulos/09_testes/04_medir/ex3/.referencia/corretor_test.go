package texto

import (
	"fmt"
	"maps"
	"testing"
	"time"
)

func TestCorretor(t *testing.T) {
	for _, l := range [][]string{nil, {"a"}, {"", ""}, {"a", "b", "a", "é"}} {
		for _, sep := range []string{"", ", "} {
			if r, certo := Juntar(l, sep), JuntarLento(l, sep); r != certo {
				t.Errorf("Juntar(%q, %q) = %q; o certo e %q", l, sep, r, certo)
			}
		}
		if r, certo := Contar(l), ContarLento(l); !maps.Equal(r, certo) {
			t.Errorf("Contar(%q) = %v; o certo e %v", l, r, certo)
		}
	}
	var grande []string
	for i := range 20000 {
		grande = append(grande, fmt.Sprint("palavra", i))
	}
	if n := testing.AllocsPerRun(5, func() { Juntar(grande, ",") }); n > 40 {
		t.Errorf("Juntar faz %v alocacoes para 20000 itens; ainda cria um texto novo a cada volta", n)
	}
	inicio := time.Now()
	Contar(grande)
	if d := time.Since(inicio); d > 200*time.Millisecond {
		t.Errorf("Contar levou %v para 20000 palavras; o tempo ainda cresce com o quadrado", d)
	}
}
