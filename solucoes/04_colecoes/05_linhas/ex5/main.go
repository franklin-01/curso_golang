package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

const mediaMinima = 7

// lerAluno separa o nome e calcula a media. O ultimo retorno descreve o
// problema da linha, ou e "" quando deu tudo certo.
func lerAluno(linha string) (nome string, media float64, problema string) {
	partes := strings.Split(linha, ":")
	if len(partes) != 2 {
		return "", 0, "formato invalido"
	}
	notas := strings.Fields(partes[1])
	if len(notas) == 0 {
		return "", 0, "sem notas"
	}
	soma := 0.0
	for _, texto := range notas {
		nota, err := strconv.ParseFloat(texto, 64)
		if err != nil || nota < 0 || nota > 10 {
			return "", 0, fmt.Sprintf("nota invalida %q", texto)
		}
		soma += nota
	}
	return strings.TrimSpace(partes[0]), soma / float64(len(notas)), ""
}

func situacao(media float64) string {
	if media >= mediaMinima {
		return "aprovado"
	}
	return "reprovado"
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	medias := make(map[string]float64)
	var nomes, problemas []string

	for numero := 1; leitor.Scan(); numero++ {
		linha := strings.TrimSpace(leitor.Text())
		if linha == "" {
			continue
		}
		nome, media, problema := lerAluno(linha)
		if problema != "" {
			problemas = append(problemas, fmt.Sprintf("linha %d: %s", numero, problema))
			continue
		}
		if _, existe := medias[nome]; !existe {
			nomes = append(nomes, nome)
		}
		medias[nome] = media
	}

	slices.SortFunc(nomes, func(a, b string) int {
		if medias[a] > medias[b] {
			return -1
		}
		if medias[a] < medias[b] {
			return 1
		}
		return strings.Compare(a, b)
	})

	if len(nomes) == 0 {
		fmt.Println("Nenhum aluno")
	}
	for _, nome := range nomes {
		fmt.Printf("%-20s%5.2f  %s\n", nome, medias[nome], situacao(medias[nome]))
	}
	if len(problemas) > 0 {
		fmt.Println("Problemas:")
		for _, p := range problemas {
			fmt.Println(p)
		}
	}
	if len(nomes) > 0 {
		fmt.Println("Melhor aluno:", nomes[0])
	}
}
