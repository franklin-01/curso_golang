package main

import (
	"errors"
	"fmt"
	"strings"
)

type ErroCampo struct {
	Campo  string
	Motivo string
}

func (e *ErroCampo) Error() string {
	return e.Campo + ": " + e.Motivo
}

type Cadastro struct {
	Nome  string
	Email string
	Idade int
}

func (c Cadastro) Validar() error {
	var erros []error
	if c.Nome == "" {
		erros = append(erros, &ErroCampo{Campo: "nome", Motivo: "obrigatorio"})
	}
	if !strings.Contains(c.Email, "@") {
		erros = append(erros, &ErroCampo{Campo: "email", Motivo: "invalido"})
	}
	if c.Idade < 18 {
		erros = append(erros, &ErroCampo{Campo: "idade", Motivo: "menor de 18"})
	}
	return errors.Join(erros...)
}

func main() {
	for _, c := range []Cadastro{{"Ana", "ana@x", 20}, {"", "x", 10}} {
		err := c.Validar()
		if err == nil {
			fmt.Println("Cadastro valido")
			continue
		}
		fmt.Println(err)
		var ec *ErroCampo
		if errors.As(err, &ec) {
			fmt.Println("Comece por:", ec.Campo)
		}
	}
}
