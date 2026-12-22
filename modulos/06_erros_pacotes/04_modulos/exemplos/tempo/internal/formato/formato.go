// Package formato converte segundos em textos.
package formato

import "fmt"

// Relogio devolve o tempo no formato 01:01:01.
func Relogio(segundos int) string {
	return fmt.Sprintf("%02d:%02d:%02d", segundos/3600, segundos%3600/60, segundos%60)
}
