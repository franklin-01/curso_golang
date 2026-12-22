// Package verifica descobre quais enderecos estao funcionando.
package verifica

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Buscador visita um endereco e devolve o status da resposta.
type Buscador interface {
	Buscar(ctx context.Context, url string) (status int, err error)
}

// Resultado de uma visita. Status e 0 quando nao houve resposta.
type Resultado struct {
	URL    string `json:"url"`
	Status int    `json:"status"`
	MS     int64  `json:"ms"`
	Erro   string `json:"erro"`
}

// OK diz se o endereco respondeu com sucesso.
func (r Resultado) OK() bool {
	return r.Erro == "" && r.Status >= 200 && r.Status < 300
}

// descrever simplifica um erro. O ctx e o de fora, sem o prazo da visita.
func descrever(ctx context.Context, err error) string {
	switch {
	case ctx.Err() != nil:
		return "cancelado"
	case errors.Is(err, context.DeadlineExceeded):
		return "prazo esgotado"
	}
	return "sem conexao"
}

func visitar(ctx context.Context, b Buscador, url string, prazo time.Duration) Resultado {
	r := Resultado{URL: url}
	if ctx.Err() != nil {
		r.Erro = descrever(ctx, ctx.Err())
		return r
	}
	comPrazo, cancel := context.WithTimeout(ctx, prazo)
	defer cancel()

	inicio := time.Now()
	status, err := b.Buscar(comPrazo, url)
	r.MS = time.Since(inicio).Milliseconds()
	if err != nil {
		r.Erro = descrever(ctx, err)
		return r
	}
	r.Status = status
	return r
}

// Todos visita os enderecos, com no maximo n visitas ao mesmo tempo. Os
// resultados ficam na ordem dos enderecos.
func Todos(ctx context.Context, b Buscador, urls []string, n int, prazo time.Duration) []Resultado {
	resultados := make([]Resultado, len(urls))
	indices := make(chan int)
	var wg sync.WaitGroup
	for range max(n, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range indices {
				resultados[i] = visitar(ctx, b, urls[i], prazo)
			}
		}()
	}
	for i := range urls {
		indices <- i
	}
	close(indices)
	wg.Wait()
	return resultados
}
