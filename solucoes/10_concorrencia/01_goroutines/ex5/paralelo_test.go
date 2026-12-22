package paralelo_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"paralelo"
)

var errRede = errors.New("sem rede")

func falhaNosImpares(n int) (int, error) {
	if n%2 == 1 {
		return 0, errRede
	}
	return n * 10, nil
}

func TestOrdem(t *testing.T) {
	r, err := paralelo.Mapear([]int{2, 4, 6}, falhaNosImpares)
	if err != nil || !slices.Equal(r, []int{20, 40, 60}) {
		t.Errorf("Mapear = %v, %v; esperado [20 40 60], nil", r, err)
	}
}

func TestErros(t *testing.T) {
	r, err := paralelo.Mapear([]int{2, 1, 3, 4}, falhaNosImpares)
	if !slices.Equal(r, []int{20, 0, 0, 40}) {
		t.Errorf("os resultados foram %v; esperado [20 0 0 40]", r)
	}
	if !errors.Is(err, errRede) || err.Error() != "item 1: sem rede\nitem 2: sem rede" {
		t.Errorf("o erro foi %v", err)
	}
}

func TestPanico(t *testing.T) {
	_, err := paralelo.Mapear([]int{1}, func(int) (int, error) { panic("opa") })
	if err == nil || err.Error() != "item 0: panico: opa" {
		t.Errorf("o erro foi %v; esperado \"item 0: panico: opa\"", err)
	}
}

func TestAoMesmoTempo(t *testing.T) {
	inicio := time.Now()
	paralelo.Mapear(make([]int, 10), func(int) (int, error) {
		time.Sleep(50 * time.Millisecond)
		return 0, nil
	})
	if d := time.Since(inicio); d > 400*time.Millisecond {
		t.Errorf("levou %v; em fila, seriam 500ms", d)
	}
}
