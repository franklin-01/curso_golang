package main

import (
	"fmt"
	"strconv"
)

func lerNota(texto string) (float64, error) {
	nota, err := strconv.ParseFloat(texto, 64)
	if err != nil {
		return 0, fmt.Errorf("nota invalida: %q", texto)
	}
	if nota < 0 || nota > 10 {
		return 0, fmt.Errorf("nota fora de 0 a 10: %v", nota)
	}
	return nota, nil
}

func main() {
	for {
		var texto string
		fmt.Print("Nota: ")
		fmt.Scan(&texto)
		nota, err := lerNota(texto)
		if err != nil {
			fmt.Println("Erro:", err)
			continue
		}
		fmt.Printf("Nota aceita: %.1f\n", nota)
		return
	}
}
