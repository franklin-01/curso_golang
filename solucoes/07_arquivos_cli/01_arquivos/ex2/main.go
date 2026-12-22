package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	f, err := os.OpenFile("recados.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}

	total := 0
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		linha := strings.TrimSpace(leitor.Text())
		if linha == "" {
			continue
		}
		fmt.Fprintln(f, linha)
		total++
	}
	if err := f.Close(); err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println("Recados gravados:", total)
}
