// Package pagina divide listas em paginas.
package pagina

// Dividir devolve paginas com ate tamanho itens. Um tamanho menor que 1
// vale 1.
func Dividir[T any](lista []T, tamanho int) [][]T {
	if tamanho < 0 {
		tamanho = 1
	}
	var paginas [][]T
	for len(lista) >= tamanho {
		paginas = append(paginas, lista[:tamanho])
		lista = lista[tamanho:]
	}
	return append(paginas, lista[:len(lista)/tamanho*tamanho])
}
