package main

import "fmt"

type Vagao struct {
	Carga   string
	Peso    int
	Proximo *Vagao
}

func engatar(trem *Vagao, carga string, peso int) *Vagao {
	novo := &Vagao{Carga: carga, Peso: peso}
	if trem == nil {
		return novo
	}
	ultimo := trem
	for ultimo.Proximo != nil {
		ultimo = ultimo.Proximo
	}
	ultimo.Proximo = novo
	return trem
}

func contar(trem *Vagao) int {
	total := 0
	for v := trem; v != nil; v = v.Proximo {
		total++
	}
	return total
}

func pesoTotal(trem *Vagao) int {
	total := 0
	for v := trem; v != nil; v = v.Proximo {
		total += v.Peso
	}
	return total
}

func soltar(trem *Vagao, carga string) (*Vagao, bool) {
	if trem == nil {
		return nil, false
	}
	if trem.Carga == carga {
		return trem.Proximo, true
	}
	anterior := trem
	for v := trem.Proximo; v != nil; v = v.Proximo {
		if v.Carga == carga {
			anterior.Proximo = v.Proximo
			return trem, true
		}
		anterior = v
	}
	return trem, false
}

func mostrar(trem *Vagao) {
	for v := trem; v != nil; v = v.Proximo {
		fmt.Printf("%s(%d)", v.Carga, v.Peso)
		if v.Proximo != nil {
			fmt.Print(" -> ")
		}
	}
	fmt.Println()
}

func main() {
	var trem *Vagao
	trem = engatar(trem, "soja", 40)
	trem = engatar(trem, "milho", 30)
	trem = engatar(trem, "ferro", 90)
	mostrar(trem)
	fmt.Println("Vagoes:", contar(trem), "Peso:", pesoTotal(trem))

	trem, _ = soltar(trem, "milho")
	trem, ok := soltar(trem, "ouro")
	if !ok {
		fmt.Println("Ouro nao esta no trem")
	}
	mostrar(trem)
}
