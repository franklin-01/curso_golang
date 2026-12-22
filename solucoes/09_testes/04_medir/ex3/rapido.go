package texto

import "strings"

// Juntar une as partes com o separador, com uma alocacao so.
func Juntar(partes []string, sep string) string {
	total := 0
	for _, p := range partes {
		total += len(p) + len(sep)
	}
	var b strings.Builder
	b.Grow(total)
	for i, p := range partes {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(p)
	}
	return b.String()
}

// Contar diz quantas vezes cada palavra aparece, em uma passada.
func Contar(palavras []string) map[string]int {
	r := make(map[string]int)
	for _, p := range palavras {
		r[p]++
	}
	return r
}
