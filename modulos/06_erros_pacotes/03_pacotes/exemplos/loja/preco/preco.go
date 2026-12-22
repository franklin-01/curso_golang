// Package preco calcula valores de venda.
package preco

// ComDesconto tira um percentual do valor.
func ComDesconto(valor, percentual float64) float64 {
	return valor - parte(valor, percentual)
}

// parte so existe dentro deste pacote.
func parte(valor, percentual float64) float64 {
	return valor * percentual / 100
}
