package aluno

import "testing"

func TestLer(t *testing.T) {
	a, err := Ler("Ana: 6 8")
	if err != nil || a.Nome != "Ana" || len(a.Notas) != 2 || a.Media() != 7 {
		t.Errorf("Ler(\"Ana: 6 8\") devolveu %+v e %v", a, err)
	}
	for linha, certo := range map[string]string{"Ana": "formato invalido", "Ana:": "sem notas", "Ana: x": `nota invalida: "x"`} {
		if _, err := Ler(linha); err == nil || err.Error() != certo {
			t.Errorf("Ler(%q) devolveu o erro %v; o certo e %s", linha, err, certo)
		}
	}
}
