package main

import (
	"bufio"
	"fmt"
	"os"

	"turma/aluno"
	"turma/relatorio"
)

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		a, err := aluno.Ler(leitor.Text())
		if err != nil {
			fmt.Println("Erro:", err)
			continue
		}
		fmt.Println(relatorio.Linha(a))
	}
}
