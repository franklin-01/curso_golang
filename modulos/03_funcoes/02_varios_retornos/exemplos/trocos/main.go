package main

import "fmt"

// troco devolve o valor do troco e se o pagamento foi suficiente.
func troco(preco, pago float64) (float64, bool) {
	if pago < preco {
		return 0, false
	}
	return pago - preco, true
}

func moeda(valor float64) string {
	return fmt.Sprintf("R$ %.2f", valor)
}

func main() {
	if t, ok := troco(12.5, 20); ok {
		fmt.Println("Troco:", moeda(t))
	}

	t, ok := troco(50, 20)
	if !ok {
		fmt.Println("Pagamento insuficiente")
		return
	}
	fmt.Println("Troco:", moeda(t))
}
