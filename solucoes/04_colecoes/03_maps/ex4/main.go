package main

import "fmt"

func buscarPreco(precos map[string]float64, produto string, quantidade int) (float64, bool) {
	preco, ok := precos[produto]
	if !ok || quantidade < 1 {
		return 0, false
	}
	total := preco * float64(quantidade)
	if quantidade >= 10 {
		total *= 0.90
	}
	return total, true
}

func main() {
	precos := map[string]float64{"cafe": 15, "pao": 8, "leite": 6}
	falhas := 0
	for {
		var produto string
		fmt.Print("Consulta: ")
		fmt.Scan(&produto)
		if produto == "fim" {
			break
		}
		var quantidade int
		fmt.Scan(&quantidade)

		total, ok := buscarPreco(precos, produto, quantidade)
		if !ok {
			fmt.Println("Consulta invalida")
			falhas++
			continue
		}
		fmt.Printf("R$ %.2f\n", total)
	}
	fmt.Println("Falhas:", falhas)
}
