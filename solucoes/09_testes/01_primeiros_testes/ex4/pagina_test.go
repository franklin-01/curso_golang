package pagina_test

import (
	"fmt"
	"testing"

	"pagina"
)

func confere(t *testing.T, lista []int, tamanho int, esperado string) {
	t.Helper()
	if r := fmt.Sprint(pagina.Dividir(lista, tamanho)); r != esperado {
		t.Errorf("Dividir(%v, %d) = %s; esperado %s", lista, tamanho, r, esperado)
	}
}

func TestSobraNaUltima(t *testing.T) { confere(t, []int{1, 2, 3, 4, 5}, 2, "[[1 2] [3 4] [5]]") }
func TestPaginasCheias(t *testing.T) { confere(t, []int{1, 2, 3, 4}, 2, "[[1 2] [3 4]]") }
func TestVazia(t *testing.T)         { confere(t, nil, 2, "[]") }
func TestTamanhoZero(t *testing.T)   { confere(t, []int{1, 2}, 0, "[[1] [2]]") }
