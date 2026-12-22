package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var ErrConflito = errors.New("alguns arquivos ja existiam no destino")

func subpasta(nome string) string {
	ext := strings.TrimPrefix(filepath.Ext(nome), ".")
	if ext == "" {
		return "outros"
	}
	return strings.ToLower(ext)
}

func mover(pasta, nome, destino string) error {
	if err := os.MkdirAll(filepath.Join(pasta, filepath.Dir(destino)), 0o755); err != nil {
		return err
	}
	return os.Rename(filepath.Join(pasta, nome), filepath.Join(pasta, destino))
}

func organizar(pasta string, simular bool) error {
	itens, err := os.ReadDir(pasta)
	if err != nil {
		return err
	}
	movidos := 0
	conflito := false
	for _, item := range itens {
		nome := item.Name()
		if item.IsDir() || strings.HasPrefix(nome, ".") {
			continue
		}
		destino := filepath.Join(subpasta(nome), nome)
		if _, err := os.Stat(filepath.Join(pasta, destino)); err == nil {
			fmt.Fprintln(os.Stderr, "Ja existe:", destino)
			conflito = true
			continue
		}
		if !simular {
			if err := mover(pasta, nome, destino); err != nil {
				return err
			}
		}
		fmt.Println(nome, "->", destino)
		movidos++
	}

	aviso := ""
	if simular {
		aviso = " (simulacao)"
	}
	fmt.Printf("%d arquivo(s)%s\n", movidos, aviso)
	if conflito {
		return ErrConflito
	}
	return nil
}

func main() {
	simular := flag.Bool("simular", false, "so mostra o que seria feito")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: organizar [-simular] PASTA")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	err := organizar(flag.Arg(0), *simular)
	if err != nil {
		if !errors.Is(err, ErrConflito) {
			fmt.Fprintln(os.Stderr, "Erro:", err)
		}
		os.Exit(1)
	}
}
