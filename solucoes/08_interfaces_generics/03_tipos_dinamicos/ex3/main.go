package main

import (
	"fmt"
	"strings"
)

type Aparelho interface{ Nome() string }

type Regulavel interface{ Regular(nivel int) error }

type Recarregavel interface{ Bateria() int }

type base struct{ nome string }

func (b base) Nome() string { return b.nome }

type Lampada struct{ base }

func NovaLampada(nome string) *Lampada { return &Lampada{base{nome}} }

type Ventilador struct {
	base
	nivel int
}

func NovoVentilador(nome string) *Ventilador {
	return &Ventilador{base: base{nome}, nivel: 1}
}

func (v *Ventilador) Regular(nivel int) error {
	if nivel < 1 || nivel > 3 {
		return fmt.Errorf("nivel invalido: %d", nivel)
	}
	v.nivel = nivel
	return nil
}

type Celular struct {
	base
	bateria int
}

func NovoCelular(nome string, bateria int) *Celular {
	return &Celular{base: base{nome}, bateria: bateria}
}

func (c *Celular) Bateria() int { return c.bateria }

func resumo(a Aparelho) string {
	var extras []string
	if _, ok := a.(Regulavel); ok {
		extras = append(extras, "regulavel")
	}
	if r, ok := a.(Recarregavel); ok {
		texto := fmt.Sprintf("bateria: %d%%", r.Bateria())
		if r.Bateria() < 20 {
			texto += ", carregue!"
		}
		extras = append(extras, texto)
	}
	if len(extras) == 0 {
		return a.Nome()
	}
	return fmt.Sprintf("%s (%s)", a.Nome(), strings.Join(extras, "; "))
}

func main() {
	casa := []Aparelho{NovaLampada("sala"), NovoVentilador("teto"), NovoCelular("moto", 15)}
	for _, a := range casa {
		fmt.Println(resumo(a))
	}
	for _, a := range casa {
		if r, ok := a.(Regulavel); ok {
			if err := r.Regular(7); err != nil {
				fmt.Printf("%s: %v\n", a.Nome(), err)
			}
		}
	}
}
