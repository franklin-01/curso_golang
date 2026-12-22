// Package lembrete avisa os pacientes sobre as consultas.
package lembrete

import (
	"errors"
	"fmt"
)

// Avisador envia uma mensagem para um telefone.
type Avisador interface {
	Avisar(telefone, mensagem string) error
}

// Consulta marcada por um paciente.
type Consulta struct {
	Paciente string
	Telefone string
	Data     string
	Hora     string
}

// Enviar avisa quem tem consulta na data e conta os avisos entregues.
func Enviar(a Avisador, consultas []Consulta, amanha string) (int, error) {
	enviados := 0
	var erros []error
	for _, c := range consultas {
		if c.Data != amanha {
			continue
		}
		if err := a.Avisar(c.Telefone, "Consulta amanha as "+c.Hora); err != nil {
			erros = append(erros, fmt.Errorf("%s: %w", c.Paciente, err))
			continue
		}
		enviados++
	}
	return enviados, errors.Join(erros...)
}
