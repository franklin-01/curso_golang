// Package loja informa o horario de funcionamento.
package loja

import "time"

// Relogio informa a hora.
type Relogio interface {
	Agora() time.Time
}

// Aberta diz se a loja esta aberta agora.
func Aberta(r Relogio) bool {
	agora := r.Agora()
	fecha := 18
	switch agora.Weekday() {
	case time.Sunday:
		return false
	case time.Saturday:
		fecha = 13
	}
	return agora.Hour() >= 9 && agora.Hour() < fecha
}
