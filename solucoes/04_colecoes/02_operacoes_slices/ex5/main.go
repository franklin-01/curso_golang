package main

import (
	"fmt"
	"slices"
)

func passarNaFrente(fila []string, nome string) []string {
	return append([]string{nome}, fila...)
}

func atender(fila []string) (nome string, resto []string, ok bool) {
	if len(fila) == 0 {
		return "", fila, false
	}
	return fila[0], fila[1:], true
}

func desistir(fila []string, nome string) ([]string, bool) {
	i := slices.Index(fila, nome)
	if i == -1 {
		return fila, false
	}
	return slices.Delete(slices.Clone(fila), i, i+1), true
}

func mostrar(fila []string) {
	if len(fila) == 0 {
		fmt.Println("Fila vazia")
	}
	for i, nome := range fila {
		fmt.Printf("%d. %s\n", i+1, nome)
	}
}

func lerNome() string {
	var nome string
	fmt.Scan(&nome)
	return nome
}

func main() {
	var fila, atendidos []string

posto:
	for {
		var comando string
		fmt.Print("Comando: ")
		fmt.Scan(&comando)

		switch comando {
		case "chegar":
			fila = append(fila, lerNome())
		case "urgente":
			fila = passarNaFrente(fila, lerNome())
		case "atender":
			nome, resto, ok := atender(fila)
			if !ok {
				fmt.Println("Fila vazia")
				continue
			}
			fila = resto
			atendidos = append(atendidos, nome)
			fmt.Println("Atendendo", nome)
		case "desistir":
			nome := lerNome()
			nova, ok := desistir(fila, nome)
			if !ok {
				fmt.Println(nome, "nao esta na fila")
				continue
			}
			fila = nova
			fmt.Println(nome, "saiu da fila")
		case "ver":
			mostrar(fila)
		case "sair":
			break posto
		default:
			fmt.Println("Comando invalido")
		}
	}
	fmt.Println("Atendidos:", atendidos)
}
