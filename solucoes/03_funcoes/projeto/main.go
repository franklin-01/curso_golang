package main

import (
	"fmt"
	"strconv"
)

func dividir(a, b float64) (float64, bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

func potencia(base float64, expoente int) float64 {
	resultado := 1.0
	for range expoente {
		resultado *= base
	}
	return resultado
}

func calcular(a float64, op string, b float64) (float64, string) {
	switch op {
	case "+":
		return a + b, ""
	case "-":
		return a - b, ""
	case "*":
		return a * b, ""
	case "/":
		r, ok := dividir(a, b)
		if !ok {
			return 0, "divisao por zero"
		}
		return r, ""
	case "^":
		return potencia(a, int(b)), ""
	default:
		return 0, "operador invalido"
	}
}

// resolver le o resto de uma conta, ate o sinal de igual.
func resolver(valor float64) (float64, string) {
	erro := ""
	for {
		var op string
		fmt.Scan(&op)
		if op == "=" || op == "" {
			return valor, erro
		}
		var n float64
		fmt.Scan(&n)
		if erro == "" {
			valor, erro = calcular(valor, op, n)
		}
	}
}

func main() {
	defer fmt.Println("Ate logo!")

	feitas := 0
	for {
		var texto string
		fmt.Print("Conta: ")
		fmt.Scan(&texto)
		if texto == "fim" || texto == "" {
			break
		}
		inicio, _ := strconv.ParseFloat(texto, 64)

		resultado, erro := resolver(inicio)
		if erro != "" {
			fmt.Println("Erro:", erro)
			continue
		}
		fmt.Printf("Resultado: %.2f\n", resultado)
		feitas++
	}
	fmt.Println("Contas feitas:", feitas)
}
