package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func todos(pai context.Context, limite int, tarefas ...func(context.Context) error) error {
	ctx, cancel := context.WithCancel(pai)
	defer cancel()

	var (
		wg       sync.WaitGroup
		once     sync.Once
		primeiro error
	)
	porta := make(chan struct{}, limite)
	for _, tarefa := range tarefas {
		select {
		case porta <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-porta }()
			if err := tarefa(ctx); err != nil {
				once.Do(func() {
					primeiro = err
					cancel()
				})
			}
		}()
	}
	wg.Wait()
	if primeiro != nil {
		return primeiro
	}
	return pai.Err()
}

func main() {
	inicio := time.Now()
	err := todos(context.Background(), 2,
		func(ctx context.Context) error {
			select {
			case <-time.After(5 * time.Second):
				return nil
			case <-ctx.Done():
				fmt.Println("A: cancelada")
				return ctx.Err()
			}
		},
		func(context.Context) error {
			time.Sleep(50 * time.Millisecond)
			return errors.New("B falhou")
		},
		func(context.Context) error {
			fmt.Println("C: comecou")
			return nil
		},
	)
	fmt.Println("Erro:", err)
	fmt.Println("Rapido:", time.Since(inicio) < time.Second)
}
