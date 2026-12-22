package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func umaVez(ctx context.Context, prazo time.Duration, f func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, prazo)
	defer cancel()
	return f(ctx)
}

func tentar(ctx context.Context, vezes int, prazo, pausa time.Duration, f func(context.Context) error) error {
	var err error
	for i := range vezes {
		if i > 0 {
			select {
			case <-time.After(pausa):
			case <-ctx.Done():
			}
			pausa *= 2
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err = umaVez(ctx, prazo, f); err == nil {
			return nil
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("desisti depois de %d tentativas: %w", vezes, err)
}

func main() {
	const ms = time.Millisecond
	ctx := context.Background()
	n := 0
	fmt.Println(tentar(ctx, 3, 50*ms, 10*ms, func(context.Context) error {
		n++
		fmt.Println("tentativa", n)
		if n < 3 {
			return errors.New("fora do ar")
		}
		return nil
	}))
	fmt.Println(tentar(ctx, 3, 50*ms, 10*ms, func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}))
}
