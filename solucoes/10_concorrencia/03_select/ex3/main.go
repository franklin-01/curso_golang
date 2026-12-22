package main

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrTodas = errors.New("nenhuma fonte respondeu")
	ErrPrazo = errors.New("prazo esgotado")
)

type resposta struct {
	texto string
	err   error
}

func maisRapido(fontes []func() (string, error), prazo time.Duration) (string, error) {
	respostas := make(chan resposta, len(fontes))
	for _, f := range fontes {
		go func() {
			texto, err := f()
			respostas <- resposta{texto, err}
		}()
	}

	fim := time.After(prazo)
	erros := []error{ErrTodas}
	for range fontes {
		select {
		case r := <-respostas:
			if r.err == nil {
				return r.texto, nil
			}
			erros = append(erros, r.err)
		case <-fim:
			return "", ErrPrazo
		}
	}
	return "", errors.Join(erros...)
}

func main() {
	servidor := func(texto string, espera time.Duration) func() (string, error) {
		return func() (string, error) {
			time.Sleep(espera)
			return texto, nil
		}
	}
	fontes := []func() (string, error){
		servidor("A", 200*time.Millisecond),
		servidor("B", 50*time.Millisecond),
		func() (string, error) { return "", errors.New("fora do ar") },
	}
	fmt.Println(maisRapido(fontes, time.Second))
}
