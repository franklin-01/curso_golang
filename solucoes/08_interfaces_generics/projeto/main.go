// O programa recados guarda textos em um armazem escolhido por opcao.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"exemplo.com/recados/armazem"
)

func executar(a armazem.Armazem, linha string, w io.Writer) error {
	comando, resto, _ := strings.Cut(strings.TrimSpace(linha), " ")
	chave, texto, _ := strings.Cut(strings.TrimSpace(resto), " ")
	switch {
	case comando == "guardar" && chave != "" && texto != "":
		return a.Guardar(chave, texto)
	case comando == "pegar" && chave != "" && texto == "":
		texto, err := a.Pegar(chave)
		if err == nil {
			fmt.Fprintln(w, texto)
		}
		return err
	case comando == "apagar" && chave != "" && texto == "":
		return a.Apagar(chave)
	case comando == "listar" && chave == "":
		chaves, err := a.Chaves()
		for _, c := range chaves {
			fmt.Fprintln(w, c)
		}
		return err
	}
	return errors.New("comando invalido")
}

func sair(codigo int, err error) {
	fmt.Fprintln(os.Stderr, "Erro:", err)
	os.Exit(codigo)
}

func main() {
	tipo := flag.String("tipo", "memoria", "memoria, json ou texto")
	arquivo := flag.String("arquivo", "", "onde guardar os dados")
	registro := flag.Bool("registro", false, "mostra as operacoes no stderr")
	flag.Parse()

	if *tipo != "memoria" && *arquivo == "" {
		sair(2, errors.New("falta a opcao -arquivo"))
	}
	a, err := armazem.Abrir(*tipo, *arquivo)
	if errors.Is(err, armazem.ErrTipo) {
		sair(2, err)
	}
	if err != nil {
		sair(1, err)
	}
	if *registro {
		a = armazem.ComRegistro(a, os.Stderr)
	}

	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		if err := executar(a, leitor.Text(), os.Stdout); err != nil {
			fmt.Println("Erro:", err)
		}
	}
}
