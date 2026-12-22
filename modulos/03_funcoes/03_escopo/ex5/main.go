package main

import "fmt"

func main() {
	var a1, a2, a3 float64
	fmt.Print("Notas de Ana: ")
	fmt.Scan(&a1, &a2, &a3)
	mediaAna := (a1 + a2 + a3) / 3
	if mediaAna >= 7 {
		fmt.Printf("Ana: %.1f aprovado\n", mediaAna)
	} else if mediaAna >= 5 {
		fmt.Printf("Ana: %.1f recuperacao\n", mediaAna)
	} else {
		fmt.Printf("Ana: %.1f reprovado\n", mediaAna)
	}

	var b1, b2, b3 float64
	fmt.Print("Notas de Rui: ")
	fmt.Scan(&b1, &b2, &b3)
	mediaRui := (b1 + b2 + b3) / 3
	if mediaRui >= 7 {
		fmt.Printf("Rui: %.1f aprovado\n", mediaRui)
	} else if mediaRui >= 5 {
		fmt.Printf("Rui: %.1f recuperacao\n", mediaRui)
	} else {
		fmt.Printf("Rui: %.1f reprovado\n", mediaRui)
	}

	var c1, c2, c3 float64
	fmt.Print("Notas de Bia: ")
	fmt.Scan(&c1, &c2, &c3)
	mediaBia := (c1 + c2 + c3) / 3
	if mediaBia >= 7 {
		fmt.Printf("Bia: %.1f aprovado\n", mediaBia)
	} else if mediaBia >= 5 {
		fmt.Printf("Bia: %.1f recuperacao\n", mediaBia)
	} else {
		fmt.Printf("Bia: %.1f reprovado\n", mediaBia)
	}

	fmt.Printf("Media da turma: %.1f\n", (mediaAna+mediaRui+mediaBia)/3)
}
