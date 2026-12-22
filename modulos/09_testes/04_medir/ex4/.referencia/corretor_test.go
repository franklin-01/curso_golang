package inverso

import "testing"

func TestCorretor(t *testing.T) {
	for s, certo := range map[string]string{"": "", "é": "é", "maçã": "ãçam", "a b": "b a", "日本": "本日"} {
		if r := Inverter(s); r != certo {
			t.Errorf("Inverter(%q) = %q; o certo e %q", s, r, certo)
		}
	}
	for s, certo := range map[string]bool{"": true, "  ": true, "é": true, "Éé": true, "ab": false, "aba c": false, "Socorram me subi no onibus em Marrocos": true} {
		if r := Palindromo(s); r != certo {
			t.Errorf("Palindromo(%q) = %v; o certo e %v", s, r, certo)
		}
	}
}
