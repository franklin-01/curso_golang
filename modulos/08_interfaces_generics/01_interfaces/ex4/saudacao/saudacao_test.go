package saudacao

import (
	"testing"
	"time"
)

type parado struct{ hora, minuto int }

func (p parado) Agora() time.Time {
	return time.Date(2026, 1, 1, p.hora, p.minuto, 59, 0, time.UTC)
}

func TestSaudar(t *testing.T) {
	for r, certo := range map[parado]string{
		{4, 59}: "Boa noite, Z!", {5, 0}: "Bom dia, Z!", {11, 59}: "Bom dia, Z!",
		{12, 0}: "Boa tarde, Z!", {17, 59}: "Boa tarde, Z!", {18, 0}: "Boa noite, Z!", {0, 0}: "Boa noite, Z!",
	} {
		if s := Saudar(r, "Z"); s != certo {
			t.Errorf("as %02d:%02d, Saudar devolveu %q; o certo e %q", r.hora, r.minuto, s, certo)
		}
	}
}
