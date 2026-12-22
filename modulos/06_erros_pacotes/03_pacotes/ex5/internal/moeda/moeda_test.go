package moeda

import "testing"

func TestFormatar(t *testing.T) {
	for centavos, certo := range map[int]string{1250: "R$ 12,50", 5: "R$ 0,05", 0: "R$ 0,00"} {
		if r := Formatar(centavos); r != certo {
			t.Errorf("Formatar(%d) devolveu %q; o certo e %q", centavos, r, certo)
		}
	}
}
