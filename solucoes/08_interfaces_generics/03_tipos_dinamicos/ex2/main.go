package main

import (
	"fmt"
	"strconv"
)

func somar(valores []any) (float64, []any) {
	soma := 0.0
	var ignorados []any
	for _, v := range valores {
		switch x := v.(type) {
		case int:
			soma += float64(x)
		case float64:
			soma += x
		case string:
			n, err := strconv.ParseFloat(x, 64)
			if err != nil {
				ignorados = append(ignorados, v)
				continue
			}
			soma += n
		default:
			ignorados = append(ignorados, v)
		}
	}
	return soma, ignorados
}

func main() {
	soma, ignorados := somar([]any{10, 2.5, "7.5", "abc", true, nil})
	fmt.Println("Soma:", soma)
	fmt.Println("Ignorados:", ignorados)
}
