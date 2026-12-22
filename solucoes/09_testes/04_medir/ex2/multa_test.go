package multa

import (
	"errors"
	"testing"
)

func TestCalcular(t *testing.T) {
	casos := []struct {
		nome     string
		pessoa   Pessoa
		dias     int
		esperado int
	}{
		{"sem atraso", Pessoa{}, 0, 0},
		{"poucos dias", Pessoa{}, 3, 6},
		{"decimo dia", Pessoa{}, 10, 20},
		{"decimo primeiro", Pessoa{}, 11, 23},
		{"maximo", Pessoa{}, 30, 50},
		{"aluno", Pessoa{Aluno: true}, 11, 11},
		{"aluno perto do maximo", Pessoa{Aluno: true}, 30, 40},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if r, err := Calcular(c.pessoa, c.dias); r != c.esperado || err != nil {
				t.Errorf("Calcular(%+v, %d) = %d, %v; esperado %d", c.pessoa, c.dias, r, err, c.esperado)
			}
		})
	}
}

func TestBloqueada(t *testing.T) {
	if _, err := Calcular(Pessoa{Bloqueada: true}, 5); !errors.Is(err, ErrBloqueado) {
		t.Errorf("o erro foi %v; esperado ErrBloqueado", err)
	}
}
