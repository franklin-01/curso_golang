package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func copiar(nomes []string, acrescentar bool) error {
	modo := os.O_CREATE | os.O_WRONLY
	if acrescentar {
		modo |= os.O_APPEND
	} else {
		modo |= os.O_TRUNC
	}
	destinos := []io.Writer{os.Stdout}
	for _, nome := range nomes {
		f, err := os.OpenFile(nome, modo, 0o644)
		if err != nil {
			return err
		}
		defer f.Close()
		destinos = append(destinos, f)
	}
	_, err := io.Copy(io.MultiWriter(destinos...), os.Stdin)
	return err
}

func main() {
	acrescentar := flag.Bool("a", false, "acrescenta no fim dos arquivos")
	flag.Parse()
	if err := copiar(flag.Args(), *acrescentar); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
