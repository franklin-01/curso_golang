package main

import (
	"context"
	"fmt"
	"time"
)

func repetir(ctx context.Context, intervalo time.Duration, f func()) (int, error) {
	t := time.NewTicker(intervalo)
	defer t.Stop()
	for n := 0; ; n++ {
		select {
		case <-t.C:
		case <-ctx.Done():
		}
		if err := ctx.Err(); err != nil {
			return n, err
		}
		f()
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()
	fmt.Println(repetir(ctx, 100*time.Millisecond, func() { fmt.Println("tique") }))
}
