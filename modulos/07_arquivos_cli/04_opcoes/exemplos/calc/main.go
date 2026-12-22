package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func somar(args []string) error {
	fs := flag.NewFlagSet("somar", flag.ExitOnError)
	dobro := fs.Bool("dobro", false, "dobra o resultado")
	fs.Parse(args)

	soma := 0
	for _, texto := range fs.Args() {
		n, err := strconv.Atoi(texto)
		if err != nil {
			return fmt.Errorf("numero invalido: %q", texto)
		}
		soma += n
	}
	if *dobro {
		soma *= 2
	}
	fmt.Println(soma)
	return nil
}

func repetir(args []string) error {
	fs := flag.NewFlagSet("repetir", flag.ExitOnError)
	n := fs.Int("n", 2, "quantas vezes repetir")
	sep := fs.String("sep", " ", "texto entre as repeticoes")
	fs.Parse(args)

	if fs.NArg() != 1 || *n < 1 {
		return fmt.Errorf("repetir precisa de um texto e de -n positivo")
	}
	var partes []string
	for range *n {
		partes = append(partes, fs.Arg(0))
	}
	fmt.Println(strings.Join(partes, *sep))
	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Uso: calc somar|repetir [opcoes] ARGUMENTOS...")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "somar":
		err = somar(os.Args[2:])
	case "repetir":
		err = repetir(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Comando desconhecido: %q\n", os.Args[1])
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
