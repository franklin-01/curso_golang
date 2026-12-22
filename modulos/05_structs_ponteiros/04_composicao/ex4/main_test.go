package main

import (
	"fmt"
	"testing"
)

func TestPlaylist(t *testing.T) {
	for d, certo := range map[Duracao]string{185: "3:05", 59: "0:59", 600: "10:00", 0: "0:00"} {
		if r := fmt.Sprint(d); r != certo {
			t.Errorf("Duracao(%d) aparece como %q; o certo e %q", int(d), r, certo)
		}
	}
	p := Playlist{Nome: "x", Musicas: []Musica{{"a", "A", 10}, {"b", "B", 20}, {"c", "A", 30}}}
	if p.Total() != 60 {
		t.Errorf("Total() devolveu %d segundos; o certo e 60", int(p.Total()))
	}
	f := p.Filtrar("y", func(m Musica) bool { return m.Artista == "A" })
	if f.Nome != "y" || len(f.Musicas) != 2 || len(p.Musicas) != 3 || p.Musicas[1].Titulo != "b" {
		t.Errorf("Filtrar devolveu %+v e deixou a original em %+v", f, p)
	}
	if m := p.PorArtista(); m["A"] != 2 || m["B"] != 1 {
		t.Errorf("PorArtista devolveu %v", m)
	}
}
