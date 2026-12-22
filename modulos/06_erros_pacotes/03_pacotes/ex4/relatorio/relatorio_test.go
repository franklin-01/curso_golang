package relatorio

import (
	"testing"

	"turma/aluno"
)

func TestLinha(t *testing.T) {
	a := aluno.Aluno{Nome: "Rui", Notas: []float64{5}}
	if r := Linha(a); r != "Rui         5.00  reprovado" {
		t.Errorf("Linha devolveu %q", r)
	}
}
