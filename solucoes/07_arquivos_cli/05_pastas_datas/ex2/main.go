package main

import (
	"fmt"
	"os"
)

func mostrar(pasta string) error {
	itens, err := os.ReadDir(pasta)
	if err != nil {
		return err
	}
	arquivos, pastas := 0, 0
	var total int64
	for _, item := range itens {
		if item.IsDir() {
			fmt.Printf("%10s  %s/\n", "-", item.Name())
			pastas++
			continue
		}
		info, err := item.Info()
		if err != nil {
			return err
		}
		fmt.Printf("%10d  %s\n", info.Size(), item.Name())
		arquivos++
		total += info.Size()
	}
	fmt.Printf("%d arquivo(s), %d pasta(s), %d bytes\n", arquivos, pastas, total)
	return nil
}

func main() {
	pasta := "."
	if len(os.Args) > 1 {
		pasta = os.Args[1]
	}
	if err := mostrar(pasta); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
