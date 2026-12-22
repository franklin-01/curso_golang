package main

import (
	"fmt"
	"os"
	"time"
)

func mostrar(pasta string) error {
	itens, err := os.ReadDir(pasta)
	if err != nil {
		return err
	}
	for _, item := range itens {
		if item.IsDir() {
			continue
		}
		info, err := item.Info()
		if err != nil {
			return err
		}
		dias := int(time.Since(info.ModTime()).Hours() / 24)
		fmt.Printf("%s  %4d dia(s)  %s\n",
			info.ModTime().Format("02/01/2006 15:04"), dias, item.Name())
	}
	return nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Uso: recentes PASTA")
		os.Exit(2)
	}
	if err := mostrar(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
