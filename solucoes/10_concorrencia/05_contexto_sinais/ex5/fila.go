// Package fila faz trabalhos em segundo plano e encerra sem perde-los.
package fila

import (
	"context"
	"errors"
	"sync"
)

// ErrFechada indica uma fila que nao aceita mais trabalhos.
var ErrFechada = errors.New("fila fechada")

// Fila distribui trabalhos entre trabalhadores. Crie com Nova.
type Fila struct {
	trabalhos chan string
	cancel    context.CancelFunc // cancela os trabalhos em andamento
	parados   chan struct{}      // fechado quando os trabalhadores param

	uma      sync.Once
	fechando chan struct{} // fechado no comeco do Encerrar

	mu      sync.RWMutex // quem envia segura para leitura
	fechada bool         // protegido por mu
}

// Nova comeca os trabalhadores.
func Nova(trabalhadores, tamanho int, f func(context.Context, string)) *Fila {
	ctx, cancel := context.WithCancel(context.Background())
	q := &Fila{
		trabalhos: make(chan string, max(tamanho, 0)),
		cancel:    cancel,
		parados:   make(chan struct{}),
		fechando:  make(chan struct{}),
	}
	var wg sync.WaitGroup
	for range max(trabalhadores, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range q.trabalhos {
				if ctx.Err() == nil { // depois do prazo, descarta
					f(ctx, t)
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		cancel()
		close(q.parados)
	}()
	return q
}

// Enviar aceita um trabalho, ou espera por um lugar.
func (q *Fila) Enviar(ctx context.Context, trabalho string) error {
	q.mu.RLock()
	defer q.mu.RUnlock()
	if q.fechada {
		return ErrFechada
	}
	select {
	case q.trabalhos <- trabalho:
		return nil
	case <-q.fechando:
		return ErrFechada
	case <-ctx.Done(): // enviar
		return ctx.Err()
	}
}

// Encerrar faz o que ja foi aceito. Se o ctx acabar antes, cancela o que
// esta em andamento e descarta o resto.
func (q *Fila) Encerrar(ctx context.Context) error {
	q.uma.Do(func() {
		close(q.fechando) // solta quem espera um lugar
		q.mu.Lock()       // agora ninguem esta enviando
		defer q.mu.Unlock()
		q.fechada = true
		close(q.trabalhos)
	})
	select {
	case <-q.parados:
		return nil
	case <-ctx.Done():
		q.cancel()
		<-q.parados
		return ctx.Err() // encerrar
	}
}
