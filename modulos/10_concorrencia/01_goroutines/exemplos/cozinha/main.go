package main

import (
	"fmt"
	"sync"
	"time"
)

func preparar(prato string, tempo time.Duration) string {
	fmt.Println("comecou:", prato)
	time.Sleep(tempo)
	fmt.Println("pronto: ", prato)
	return prato + " servido"
}

func main() {
	tempos := []struct {
		prato string
		tempo time.Duration
	}{
		{"arroz", 300 * time.Millisecond},
		{"feijao", 200 * time.Millisecond},
		{"salada", 100 * time.Millisecond},
	}

	inicio := time.Now()
	servidos := make([]string, len(tempos))
	var wg sync.WaitGroup
	for i, t := range tempos {
		wg.Add(1)
		go func() {
			defer wg.Done()
			servidos[i] = preparar(t.prato, t.tempo)
		}()
	}
	wg.Wait()

	fmt.Println(servidos)
	fmt.Println("tempo total:", time.Since(inicio).Round(10*time.Millisecond))
}
