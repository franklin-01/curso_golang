// Package preco calcula descontos.
package preco

const maximo = 50

// ComDesconto tira um percentual do valor. Acima de 50, vale 50.
func ComDesconto(valor, percentual int) int {
	if percentual > maximo {
		percentual = maximo
	}
	return valor - valor*percentual/100
}
