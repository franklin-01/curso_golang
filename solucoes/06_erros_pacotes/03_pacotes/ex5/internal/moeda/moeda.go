// Package moeda formata valores em reais.
package moeda

import "fmt"

// Formatar recebe centavos e devolve um texto como "R$ 12,50".
func Formatar(centavos int) string {
	return fmt.Sprintf("R$ %d,%02d", centavos/100, centavos%100)
}
