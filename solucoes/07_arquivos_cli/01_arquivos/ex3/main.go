package main

import (
	"bufio"
	"fmt"
	"os"
)

func numerar(origem, destino string) (int, error) {
	entrada, err := os.Open(origem)
	if err != nil {
		return 0, fmt.Errorf("numerar: %w", err)
	}
	defer entrada.Close()

	saida, err := os.Create(destino)
	if err != nil {
		return 0, fmt.Errorf("numerar: %w", err)
	}

	total := 0
	leitor := bufio.NewScanner(entrada)
	for leitor.Scan() {
		total++
		fmt.Fprintf(saida, "%3d  %s\n", total, leitor.Text())
	}
	if err := leitor.Err(); err != nil {
		saida.Close()
		return 0, fmt.Errorf("numerar: %w", err)
	}
	if err := saida.Close(); err != nil {
		return 0, fmt.Errorf("numerar: %w", err)
	}
	return total, nil
}

func main() {
	n, err := numerar("entrada.txt", "numerado.txt")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println("Linhas:", n)
}
