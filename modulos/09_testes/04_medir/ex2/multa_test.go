package multa

import "testing"

func TestSemAtraso(t *testing.T) {
	if r, err := Calcular(Pessoa{}, 0); r != 0 || err != nil {
		t.Errorf("Calcular com 0 dias = %d, %v; esperado 0, nil", r, err)
	}
}

func TestPoucosDias(t *testing.T) {
	if r, err := Calcular(Pessoa{}, 3); r != 6 || err != nil {
		t.Errorf("Calcular com 3 dias = %d, %v; esperado 6, nil", r, err)
	}
}
