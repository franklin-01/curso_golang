package main

import (
	"fmt"

	"memoria/cache"
)

func main() {
	c := cache.Novo[int, int](2)
	c.AoDescartar(func(n, _ int) { fmt.Println("descartado:", n) })
	for {
		var n int
		if _, err := fmt.Scan(&n); err != nil {
			return
		}
		if v, ok := c.Pegar(n); ok {
			fmt.Printf("%d: %d (cache)\n", n, v)
			continue
		}
		c.Guardar(n, n*n)
		fmt.Printf("%d: %d (calculado)\n", n, n*n)
	}
}
