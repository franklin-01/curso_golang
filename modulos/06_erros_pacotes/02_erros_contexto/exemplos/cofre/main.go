package main

import (
	"errors"
	"fmt"
)

var ErrSenha = errors.New("senha incorreta")

type ErroBloqueio struct {
	Minutos int
}

func (e *ErroBloqueio) Error() string {
	return fmt.Sprintf("bloqueado por %d minutos", e.Minutos)
}

func abrir(senha string, tentativas int) error {
	if tentativas >= 3 {
		return fmt.Errorf("abrir cofre: %w", &ErroBloqueio{Minutos: 10})
	}
	if senha != "1234" {
		return fmt.Errorf("abrir cofre: %w", ErrSenha)
	}
	return nil
}

func main() {
	for tentativas, senha := range []string{"1111", "1234", "0000", "1234"} {
		err := abrir(senha, tentativas)
		var bloqueio *ErroBloqueio
		switch {
		case err == nil:
			fmt.Println("Aberto")
		case errors.Is(err, ErrSenha):
			fmt.Println("Tente de novo:", err)
		case errors.As(err, &bloqueio):
			fmt.Println("Espere", bloqueio.Minutos, "minutos")
		}
	}
}
