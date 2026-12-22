package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const uso = `Uso: diario COMANDO [opcoes]
  escrever [-data D] TEXTO...
  ler [-data D]
  listar
  buscar TEXTO`

var ErrUso = errors.New("uso incorreto")

func pasta() string {
	if p := os.Getenv("DIARIO_PASTA"); p != "" {
		return p
	}
	return "diario"
}

func caminho(data time.Time) string {
	return filepath.Join(pasta(), data.Format("2006"), data.Format("01"),
		data.Format(time.DateOnly)+".txt")
}

func lerData(texto string) (time.Time, error) {
	data, err := time.Parse(time.DateOnly, texto)
	if err != nil {
		return time.Time{}, fmt.Errorf("data invalida: %q", texto)
	}
	return data, nil
}

func lerLinhas(arquivo string) ([]string, error) {
	f, err := os.Open(arquivo)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var linhas []string
	leitor := bufio.NewScanner(f)
	for leitor.Scan() {
		linhas = append(linhas, leitor.Text())
	}
	return linhas, leitor.Err()
}

// arquivos devolve os caminhos de todos os dias, em ordem.
func arquivos() ([]string, error) {
	var lista []string
	err := filepath.WalkDir(pasta(), func(c string, item fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !item.IsDir() && filepath.Ext(c) == ".txt" {
			lista = append(lista, c)
		}
		return nil
	})
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return lista, err
}

func dia(arquivo string) string {
	return strings.TrimSuffix(filepath.Base(arquivo), ".txt")
}

// lerOpcoes interpreta a opcao -data e devolve os argumentos restantes.
func lerOpcoes(comando string, args []string) (time.Time, []string, error) {
	opcoes := flag.NewFlagSet(comando, flag.ExitOnError)
	texto := opcoes.String("data", time.Now().Format(time.DateOnly), "o dia")
	opcoes.Parse(args)
	data, err := lerData(*texto)
	return data, opcoes.Args(), err
}

func escrever(args []string) error {
	data, palavras, err := lerOpcoes("escrever", args)
	if err != nil {
		return err
	}
	if len(palavras) == 0 {
		return ErrUso
	}
	arquivo := caminho(data)
	if err := os.MkdirAll(filepath.Dir(arquivo), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(arquivo, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	fmt.Fprintln(f, strings.Join(palavras, " "))
	return f.Close()
}

func ler(args []string) error {
	data, resto, err := lerOpcoes("ler", args)
	if err != nil {
		return err
	}
	if len(resto) != 0 {
		return ErrUso
	}
	linhas, err := lerLinhas(caminho(data))
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("nada escrito em %s", data.Format(time.DateOnly))
	}
	if err != nil {
		return err
	}
	for _, linha := range linhas {
		fmt.Println(linha)
	}
	return nil
}

func listar(args []string) error {
	if len(args) != 0 {
		return ErrUso
	}
	lista, err := arquivos()
	if err != nil {
		return err
	}
	if len(lista) == 0 {
		fmt.Println("Diario vazio")
	}
	for _, arquivo := range lista {
		linhas, err := lerLinhas(arquivo)
		if err != nil {
			return err
		}
		fmt.Printf("%s  %d linha(s)\n", dia(arquivo), len(linhas))
	}
	return nil
}

func buscar(args []string) error {
	if len(args) != 1 {
		return ErrUso
	}
	lista, err := arquivos()
	if err != nil {
		return err
	}
	texto := strings.ToLower(args[0])
	achou := false
	for _, arquivo := range lista {
		linhas, err := lerLinhas(arquivo)
		if err != nil {
			return err
		}
		for _, linha := range linhas {
			if strings.Contains(strings.ToLower(linha), texto) {
				fmt.Printf("%s: %s\n", dia(arquivo), linha)
				achou = true
			}
		}
	}
	if !achou {
		return errors.New("nada encontrado")
	}
	return nil
}

func executar(args []string) error {
	if len(args) == 0 {
		return ErrUso
	}
	switch args[0] {
	case "escrever":
		return escrever(args[1:])
	case "ler":
		return ler(args[1:])
	case "listar":
		return listar(args[1:])
	case "buscar":
		return buscar(args[1:])
	}
	return ErrUso
}

func main() {
	err := executar(os.Args[1:])
	if errors.Is(err, ErrUso) {
		fmt.Fprintln(os.Stderr, uso)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
