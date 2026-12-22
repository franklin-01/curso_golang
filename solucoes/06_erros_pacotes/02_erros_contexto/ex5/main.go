package main

import (
	"errors"
	"fmt"
)

var ErrTemporario = errors.New("falha temporaria")

type ErroPanico struct {
	Valor any
}

func (e *ErroPanico) Error() string {
	return fmt.Sprintf("panico: %v", e.Valor)
}

func proteger(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &ErroPanico{Valor: r}
		}
	}()
	return f()
}

func tentar(vezes int, f func() error) error {
	var err error
	for range vezes {
		err = proteger(f)
		if !errors.Is(err, ErrTemporario) {
			return err // deu certo (nil) ou nao adianta repetir
		}
	}
	return fmt.Errorf("desisti apos %d tentativas: %w", vezes, err)
}

type Tarefa struct {
	Nome     string
	Executar func() error
}

func tarefas() []Tarefa {
	envios := 0
	return []Tarefa{
		{"backup", func() error { return nil }},
		{"email", func() error {
			envios++
			if envios <= 2 {
				return ErrTemporario
			}
			return nil
		}},
		{"relatorio", func() error {
			var linhas []string
			indice := 5
			fmt.Println(linhas[indice])
			return nil
		}},
		{"sincronia", func() error { return ErrTemporario }},
	}
}

func main() {
	falhas := 0
	for _, t := range tarefas() {
		err := tentar(3, t.Executar)
		var panico *ErroPanico
		switch {
		case err == nil:
			fmt.Printf("%s: ok\n", t.Nome)
			continue
		case errors.As(err, &panico):
			fmt.Printf("%s: defeito no programa\n", t.Nome)
		default:
			fmt.Printf("%s: %v\n", t.Nome, err)
		}
		falhas++
	}
	fmt.Println("Falhas:", falhas)
}
