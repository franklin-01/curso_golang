// Package hora interpreta horas no formato HH:MM.
package hora

import (
	"errors"
	"strconv"
)

// Os erros devolvidos por Ler.
var (
	ErrFormato = errors.New("formato invalido")
	ErrLimite  = errors.New("hora fora do limite")
)

// Ler interpreta um texto como 08:30.
func Ler(texto string) (hora, minuto int, err error) {
	if len(texto) != 5 || texto[2] != ':' {
		return 0, 0, ErrFormato
	}
	h, err1 := strconv.ParseUint(texto[:2], 10, 8)
	m, err2 := strconv.ParseUint(texto[3:], 10, 8)
	if err1 != nil || err2 != nil {
		return 0, 0, ErrFormato
	}
	if h > 23 || m > 59 {
		return 0, 0, ErrLimite
	}
	return int(h), int(m), nil
}
