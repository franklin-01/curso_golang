// Package medida mostra duracoes de um jeito curto.
package medida

import "fmt"

// Texto mostra minutos como 1h30 ou 45min.
func Texto(minutos int) string {
	if minutos < 60 {
		return fmt.Sprintf("%dmin", minutos)
	}
	return fmt.Sprintf("%dh%02d", minutos/60, minutos%60)
}

// Duracao e um tempo em minutos.
type Duracao int

// Somar junta duas duracoes.
func (d Duracao) Somar(outra Duracao) Duracao { return d + outra }

// String usa o formato de Texto.
func (d Duracao) String() string { return Texto(int(d)) }
