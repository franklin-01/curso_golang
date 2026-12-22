// Package paralelo processa listas com uma goroutine por item.
package paralelo

import (
	"errors"
	"fmt"
	"sync"
)

// chamar executa f e transforma um panic em erro.
func chamar[T, R any](f func(T) (R, error), item T) (r R, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panico: %v", p)
		}
	}()
	return f(item)
}

// Mapear chama f para cada item, ao mesmo tempo. Os resultados ficam na
// ordem da lista, e o erro junta todas as falhas.
func Mapear[T, R any](lista []T, f func(T) (R, error)) ([]R, error) {
	resultados := make([]R, len(lista))
	erros := make([]error, len(lista))
	var wg sync.WaitGroup
	for i, item := range lista {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := chamar(f, item)
			if err != nil {
				erros[i] = fmt.Errorf("item %d: %w", i, err)
				return
			}
			resultados[i] = r
		}()
	}
	wg.Wait()
	return resultados, errors.Join(erros...)
}
