package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

const arquivo = "compras.txt"

func acrescentar(item string) error {
	f, err := os.OpenFile(arquivo, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	fmt.Fprintln(f, item)
	return f.Close()
}

func contar() (int, error) {
	f, err := os.Open(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	defer f.Close()

	total := 0
	leitor := bufio.NewScanner(f)
	for leitor.Scan() {
		total++
	}
	return total, leitor.Err()
}

func main() {
	antes, err := contar()
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	if err := acrescentar("cafe"); err != nil {
		fmt.Println("Erro:", err)
		return
	}
	depois, _ := contar()
	fmt.Println("Linhas antes:", antes, "- depois:", depois)
}
