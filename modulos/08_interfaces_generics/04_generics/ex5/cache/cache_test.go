package cache_test

import (
	"fmt"
	"testing"

	"memoria/cache"
)

func TestCache(t *testing.T) {
	c := cache.Novo[string, int](2)
	fora := ""
	c.AoDescartar(func(k string, v int) { fora += fmt.Sprint(k, v, " ") })
	c.Guardar("a", 1)
	c.Guardar("b", 2)
	c.Pegar("a")
	c.Guardar("c", 3)
	if _, ok := c.Pegar("b"); ok || c.Tamanho() != 2 {
		t.Errorf("b deveria ter sido descartado, porque a foi usado depois")
	}
	if v, ok := c.Pegar("a"); v != 1 || !ok {
		t.Errorf("Pegar(a) devolveu %d e %v; o certo e 1 e true", v, ok)
	}
	c.Guardar("c", 30)
	c.Guardar("d", 4)
	if v, ok := c.Pegar("c"); v != 30 || !ok {
		t.Errorf("Pegar(c) devolveu %d e %v; trocar o valor tambem conta como uso", v, ok)
	}
	if fora != fmt.Sprint("b", 2, " ")+fmt.Sprint("a", 1, " ") {
		t.Errorf("os descartes foram %q", fora)
	}
}

func TestLimites(t *testing.T) {
	c := cache.Novo[int, string](0)
	c.Guardar(1, "a")
	c.Guardar(2, "b")
	if v, ok := c.Pegar(2); v != "b" || !ok || c.Tamanho() != 1 {
		t.Errorf("com limite 0, o cache deve guardar 1 item")
	}
	if v, ok := c.Pegar(1); v != "" || ok {
		t.Errorf("Pegar de uma chave ausente devolveu %q e %v", v, ok)
	}
}
