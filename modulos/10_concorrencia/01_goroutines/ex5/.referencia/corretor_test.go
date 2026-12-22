package paralelo_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"paralelo"
)

func TestCorretor(t *testing.T) {
	causa := errors.New("sem rede")
	r, err := paralelo.Mapear([]int{0, 1, 2, 3, 4}, func(n int) (string, error) {
		time.Sleep(time.Duration(5-n) * 5 * time.Millisecond)
		switch n {
		case 1:
			return "lixo", causa
		case 3:
			panic("indice errado")
		}
		return fmt.Sprint("n", n), nil
	})
	if fmt.Sprintf("%q", r) != `["n0" "" "n2" "" "n4"]` {
		t.Errorf("Mapear devolveu %q", r)
	}
	if err == nil || err.Error() != "item 1: sem rede\nitem 3: panico: indice errado" || !errors.Is(err, causa) {
		t.Errorf("o erro foi:\n%v", err)
	}
	inicio := time.Now()
	if _, err := paralelo.Mapear(make([]int, 20), func(int) (int, error) { time.Sleep(50 * time.Millisecond); return 0, nil }); err != nil {
		t.Errorf("sem falhas, o erro foi %v", err)
	}
	if d := time.Since(inicio); d > 500*time.Millisecond {
		t.Errorf("20 itens de 50ms levaram %v: foram feitos em fila", d)
	}
}
