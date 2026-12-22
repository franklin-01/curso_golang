package medicoes_test

import (
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"medicoes"
)

const arquivo = "Recife;28.4\nSão Joaquim;-3.1\nRecife;30.0\nNatal;5.5\nSão Joaquim;-9.9\nRecife;-1.0\nNatal;7.0\n"

var resumo = []medicoes.Cidade{
	{Nome: "Natal", Min: 55, Max: 70, Soma: 125, Quantas: 2},
	{Nome: "Recife", Min: -10, Max: 300, Soma: 574, Quantas: 3},
	{Nome: "São Joaquim", Min: -99, Max: -31, Soma: -130, Quantas: 2},
}

func deve(t *testing.T, texto string, partes int, certo []medicoes.Cidade) {
	t.Helper()
	lista, err := medicoes.Processar(strings.NewReader(texto), int64(len(texto)), partes)
	if err != nil || !reflect.DeepEqual(lista, certo) {
		t.Errorf("Processar com %d partes = %+v, %v; esperado %+v", partes, lista, err, certo)
	}
}

func TestUmaParte(t *testing.T) { deve(t, arquivo, 1, resumo) }

func TestTodasAsDivisoes(t *testing.T) {
	for partes := 2; partes <= len(arquivo)+5; partes++ {
		deve(t, arquivo, partes, resumo)
	}
}

func TestSemQuebraNoFim(t *testing.T) { deve(t, strings.TrimSuffix(arquivo, "\n"), 3, resumo) }

func TestVazio(t *testing.T) { deve(t, "", 4, []medicoes.Cidade{}) }

func TestLinhaLonga(t *testing.T) {
	nome := strings.Repeat("x", 1000)
	deve(t, nome+";1.0\n"+nome+";2.0\n", 5, []medicoes.Cidade{{Nome: nome, Min: 10, Max: 20, Soma: 30, Quantas: 2}})
}

func TestExtremos(t *testing.T) {
	deve(t, "a;-99.9\na;99.9\na;0.0\n", 2, []medicoes.Cidade{{Nome: "a", Min: -999, Max: 999, Quantas: 3}})
}

func TestLinhasErradas(t *testing.T) {
	for _, ruim := range []string{"a", ";1.0", "a;1", "a;100.0", "a;x.0", "a;1.x", "a;-1", "a;"} {
		texto := "b;1.0\n" + ruim + "\n"
		if _, err := medicoes.Processar(strings.NewReader(texto), int64(len(texto)), 2); err == nil || !strings.Contains(err.Error(), ruim) {
			t.Errorf("com a linha %q, o erro foi %v", ruim, err)
		}
	}
}

type quebrado struct{}

func (quebrado) ReadAt([]byte, int64) (int, error) { return 0, errors.New("disco") }

func TestErroDeLeitura(t *testing.T) {
	for _, partes := range []int{1, 3} {
		if _, err := medicoes.Processar(quebrado{}, 100, partes); err == nil {
			t.Errorf("com %d partes, o erro de leitura sumiu", partes)
		}
	}
}

func BenchmarkProcessar(b *testing.B) {
	texto := strings.Repeat(arquivo, 50_000)
	for b.Loop() {
		medicoes.Processar(strings.NewReader(texto), int64(len(texto)), runtime.GOMAXPROCS(0))
	}
}
