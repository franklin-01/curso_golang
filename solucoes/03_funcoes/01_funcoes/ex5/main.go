package main

import "fmt"

const horasNormais = 160

func salarioBruto(horas int, valor float64) float64 {
	if horas <= horasNormais {
		return float64(horas) * valor
	}
	extras := horas - horasNormais
	return horasNormais*valor + float64(extras)*valor*1.5
}

func desconto(bruto float64) float64 {
	switch {
	case bruto <= 2000:
		return 0
	case bruto <= 4000:
		return bruto * 0.10
	default:
		return bruto * 0.20
	}
}

func liquido(horas int, valor float64) float64 {
	bruto := salarioBruto(horas, valor)
	return bruto - desconto(bruto)
}

func main() {
	total := 0.0
	for {
		var nome string
		var horas int
		var valor float64
		fmt.Print("Nome: ")
		fmt.Scan(&nome)
		if nome == "fim" {
			break
		}
		fmt.Print("Horas: ")
		fmt.Scan(&horas)
		fmt.Print("Valor: ")
		fmt.Scan(&valor)

		bruto := salarioBruto(horas, valor)
		receber := liquido(horas, valor)
		fmt.Printf("%-10s%10.2f%10.2f%10.2f\n", nome, bruto, desconto(bruto), receber)
		total += receber
	}
	fmt.Printf("Total: R$ %.2f\n", total)
}
