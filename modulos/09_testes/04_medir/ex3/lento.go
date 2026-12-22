// Package texto junta e conta palavras.
package texto

// JuntarLento une as partes com o separador entre elas.
func JuntarLento(partes []string, sep string) string {
	r := ""
	for i, p := range partes {
		if i > 0 {
			r += sep
		}
		r += p
	}
	return r
}

// ContarLento diz quantas vezes cada palavra aparece.
func ContarLento(palavras []string) map[string]int {
	r := make(map[string]int)
	for _, p := range palavras {
		n := 0
		for _, outra := range palavras {
			if outra == p {
				n++
			}
		}
		r[p] = n
	}
	return r
}
