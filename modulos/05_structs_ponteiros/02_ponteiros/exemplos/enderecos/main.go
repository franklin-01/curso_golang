package main

import "fmt"

type Lampada struct {
	Local string
	Acesa bool
}

func alternar(l *Lampada) {
	l.Acesa = !l.Acesa
}

func buscar(lampadas []Lampada, local string) *Lampada {
	for i := range lampadas {
		if lampadas[i].Local == local {
			return &lampadas[i]
		}
	}
	return nil
}

func main() {
	x := 10
	p := &x
	*p = 50
	fmt.Println("x vale", x)

	casa := []Lampada{{Local: "sala"}, {Local: "quarto", Acesa: true}}
	for _, local := range []string{"sala", "quarto", "garagem"} {
		l := buscar(casa, local)
		if l == nil {
			fmt.Println("Nao ha lampada em:", local)
			continue
		}
		alternar(l)
	}
	fmt.Printf("%+v\n", casa)
}
