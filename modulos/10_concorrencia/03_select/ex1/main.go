package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrPrazo = errors.New("prazo esgotado")

func comPrazo(f func() string, prazo time.Duration) (string, error) {
	// Complete aqui.
	return f(), nil
}

func main() {
	rapida := func() string { return "rapida" }
	lenta := func() string {
		time.Sleep(500 * time.Millisecond)
		return "lenta"
	}
	fmt.Println(comPrazo(rapida, 200*time.Millisecond))
	fmt.Println(comPrazo(lenta, 100*time.Millisecond))
}
