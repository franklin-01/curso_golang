package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	linhas, vazias := 0, 0
	for leitor.Scan() {
		linhas++
		linha := leitor.Text()
		if strings.TrimSpace(linha) == "" {
			vazias++
		}
		fmt.Printf("%3d  %s\n", linhas, linha)
	}
	fmt.Println("Linhas:", linhas)
	fmt.Println("Vazias:", vazias)
}
