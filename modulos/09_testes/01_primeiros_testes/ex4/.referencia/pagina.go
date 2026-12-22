// Package pagina divide listas em paginas.
package pagina

// Dividir devolve paginas com ate tamanho itens. Um tamanho menor que 1
// vale 1.
func Dividir[T any](lista []T, tamanho int) [][]T {
	tamanho = max(tamanho, 1)
	var paginas [][]T
	for len(lista) > 0 {
		n := min(tamanho, len(lista))
		paginas = append(paginas, lista[:n])
		lista = lista[n:]
	}
	return paginas
}
