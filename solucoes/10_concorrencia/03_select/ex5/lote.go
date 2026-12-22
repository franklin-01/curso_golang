// Package lote junta itens de um canal em lotes.
package lote

import "time"

// Agrupar entrega lotes com ate maximo itens. Um lote incompleto sai
// quando passa o tempo espera desde o primeiro item dele.
func Agrupar[T any](entrada <-chan T, maximo int, espera time.Duration) <-chan []T {
	maximo = max(maximo, 1)
	saida := make(chan []T)
	go func() {
		defer close(saida)
		var lote []T
		var prazo <-chan time.Time // nil: desligado enquanto nao ha itens
		entregar := func() {
			if len(lote) > 0 {
				saida <- lote
			}
			lote, prazo = nil, nil
		}
		for {
			select {
			case item, ok := <-entrada:
				if !ok {
					entregar()
					return
				}
				lote = append(lote, item)
				if len(lote) == 1 {
					prazo = time.After(espera)
				}
				if len(lote) >= maximo {
					entregar()
				}
			case <-prazo:
				entregar()
			}
		}
	}()
	return saida
}
