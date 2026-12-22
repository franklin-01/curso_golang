// Package recibo monta recibos de compra.
package recibo

import "fmt"

// Item de uma compra. O preco e em centavos.
type Item struct {
	Nome  string
	Quant int
	Preco int
}

func reais(centavos int) string { return fmt.Sprintf("R$ %d,%02d", centavos/100, centavos%100) }

// Recibo mostra uma linha por item, e o total.
func Recibo(itens []Item) string {
	s := ""
	total := 0
	for i, it := range itens {
		subtotal := it.Quant * it.Preco
		total += subtotal
		s += fmt.Sprintf("%d. %s: %d x %s = %s\n", i+1, it.Nome, it.Quant, reais(it.Preco), reais(subtotal))
	}
	return s + "total: " + reais(total) + "\n"
}
