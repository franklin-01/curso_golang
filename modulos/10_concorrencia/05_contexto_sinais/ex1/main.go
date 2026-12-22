package main

import (
	"context"
	"fmt"
	"time"
)

func repetir(ctx context.Context, intervalo time.Duration, f func()) (int, error) {
	// Complete aqui.
	return 0, nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()
	fmt.Println(repetir(ctx, 100*time.Millisecond, func() { fmt.Println("tique") }))
}
