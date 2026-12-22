package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func contar(ctx context.Context) error {
	t := time.NewTicker(300 * time.Millisecond)
	defer t.Stop()
	for n := 1; ; n++ {
		select {
		case <-t.C:
			fmt.Println(n)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	err := contar(ctx)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Println("acabou o tempo")
	case errors.Is(err, context.Canceled):
		fmt.Println("voce pediu para parar")
	}
	fmt.Println("tchau!")
}
