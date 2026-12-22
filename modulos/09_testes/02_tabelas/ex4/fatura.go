// Package fatura escreve faturas em texto.
package fatura

import (
	"fmt"
	"io"
)

// Item e uma linha da fatura. O preco esta em centavos.
type Item struct {
	Nome       string
	Quantidade int
	Preco      int
}

// Fatura tem os itens e um desconto em porcentagem.
type Fatura struct {
	Cliente  string
	Itens    []Item
	Desconto int
}

func reais(centavos int) string {
	return fmt.Sprintf("%d,%02d", centavos/100, centavos%100)
}

// Escrever mostra a fatura em w.
func (f Fatura) Escrever(w io.Writer) {
	fmt.Fprintf(w, "FATURA DE %s\n\n", f.Cliente)
	if len(f.Itens) == 0 {
		fmt.Fprintln(w, "Nenhum item.")
		return
	}
	total := 0
	for _, i := range f.Itens {
		subtotal := i.Quantidade * i.Preco
		fmt.Fprintf(w, "%-15s %3d x %8s = %9s\n", i.Nome, i.Quantidade, reais(i.Preco), reais(subtotal))
		total += subtotal
	}
	if f.Desconto > 0 {
		valor := total * f.Desconto / 100
		fmt.Fprintf(w, "\nDesconto de %d%%: %s\n", f.Desconto, reais(valor))
		total -= valor
	}
	fmt.Fprintf(w, "\nTOTAL: R$ %s\n", reais(total))
}
