package texto

import (
	"fmt"
	"maps"
	"testing"
)

func casos() map[string][]string {
	return map[string][]string{
		"vazia":     nil,
		"uma":       {"a"},
		"repetidas": {"a", "b", "a"},
		"vazias":    {"", "x", ""},
	}
}

func TestJuntar(t *testing.T) {
	for nome, lista := range casos() {
		t.Run(nome, func(t *testing.T) {
			if r, certo := Juntar(lista, ", "), JuntarLento(lista, ", "); r != certo {
				t.Errorf("Juntar(%q) = %q; esperado %q", lista, r, certo)
			}
		})
	}
}

func TestContar(t *testing.T) {
	for nome, lista := range casos() {
		t.Run(nome, func(t *testing.T) {
			if r, certo := Contar(lista), ContarLento(lista); !maps.Equal(r, certo) {
				t.Errorf("Contar(%q) = %v; esperado %v", lista, r, certo)
			}
		})
	}
}

func mil() []string {
	var lista []string
	for i := range 1000 {
		lista = append(lista, fmt.Sprint("palavra", i%300))
	}
	return lista
}

func BenchmarkJuntarLento(b *testing.B) {
	lista := mil()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		JuntarLento(lista, ",")
	}
}

func BenchmarkJuntar(b *testing.B) {
	lista := mil()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Juntar(lista, ",")
	}
}

func BenchmarkContarLento(b *testing.B) {
	lista := mil()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ContarLento(lista)
	}
}

func BenchmarkContar(b *testing.B) {
	lista := mil()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Contar(lista)
	}
}
