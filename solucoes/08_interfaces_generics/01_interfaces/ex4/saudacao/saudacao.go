// Package saudacao cumprimenta conforme a hora.
package saudacao

import (
	"fmt"
	"time"
)

// Relogio informa a hora. Nos testes, pode ser um relogio parado.
type Relogio interface {
	Agora() time.Time
}

// Saudar cumprimenta a pessoa conforme a hora do relogio.
func Saudar(r Relogio, nome string) string {
	periodo := "Boa noite"
	switch h := r.Agora().Hour(); {
	case h >= 5 && h < 12:
		periodo = "Bom dia"
	case h >= 12 && h < 18:
		periodo = "Boa tarde"
	}
	return fmt.Sprintf("%s, %s!", periodo, nome)
}
