package hora_test

import (
	"errors"
	"testing"

	"hora"
)

func confereHora(t *testing.T, texto string, h, m int) {
	t.Helper()
	gotH, gotM, err := hora.Ler(texto)
	if err != nil || gotH != h || gotM != m {
		t.Errorf("Ler(%q) = %d, %d, %v; esperado %d, %d, nil", texto, gotH, gotM, err, h, m)
	}
}

func confereErro(t *testing.T, texto string, esperado error) {
	t.Helper()
	if _, _, err := hora.Ler(texto); !errors.Is(err, esperado) {
		t.Errorf("Ler(%q) devolveu o erro %v; esperado %v", texto, err, esperado)
	}
}

func TestComum(t *testing.T)     { confereHora(t, "08:30", 8, 30) }
func TestUltima(t *testing.T)    { confereHora(t, "23:59", 23, 59) }
func TestPrimeira(t *testing.T)  { confereHora(t, "00:00", 0, 0) }
func TestHora24(t *testing.T)    { confereErro(t, "24:00", hora.ErrLimite) }
func TestMinuto60(t *testing.T)  { confereErro(t, "12:60", hora.ErrLimite) }
func TestSeparador(t *testing.T) { confereErro(t, "08-30", hora.ErrFormato) }
func TestLetras(t *testing.T)    { confereErro(t, "ab:cd", hora.ErrFormato) }
func TestTamanho(t *testing.T)   { confereErro(t, "8:30", hora.ErrFormato) }
