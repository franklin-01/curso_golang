// Package recibo monta recibos de compra.
package recibo

import "strconv"

// Item de uma compra. O preco e em centavos.
type Item struct {
	Nome  string
	Quant int
	Preco int
}

func reais(b []byte, centavos int) []byte {
	b = append(b, "R$ "...)
	b = strconv.AppendInt(b, int64(centavos/100), 10)
	resto := centavos % 100
	return append(b, ',', '0'+byte(resto/10), '0'+byte(resto%10))
}

// tamanho estima, com folga, quantos bytes o recibo ocupa.
func tamanho(itens []Item) int {
	n := 40
	for _, it := range itens {
		n += len(it.Nome) + 80
	}
	return n
}

// Recibo mostra uma linha por item, e o total.
func Recibo(itens []Item) string {
	b := make([]byte, 0, tamanho(itens))
	total := 0
	for i, it := range itens {
		subtotal := it.Quant * it.Preco
		total += subtotal
		b = strconv.AppendInt(b, int64(i+1), 10)
		b = append(b, ". "...)
		b = append(b, it.Nome...)
		b = append(b, ": "...)
		b = strconv.AppendInt(b, int64(it.Quant), 10)
		b = append(b, " x "...)
		b = reais(b, it.Preco)
		b = append(b, " = "...)
		b = reais(b, subtotal)
		b = append(b, '\n')
	}
	b = append(b, "total: "...)
	b = reais(b, total)
	b = append(b, '\n')
	return string(b)
}
