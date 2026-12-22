package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

type achado struct {
	caminho string
	linhas  []string
	err     error
}

// caminhar manda os arquivos da pasta. O erro so vale depois do close.
func caminhar(pasta string, erro *error) <-chan string {
	caminhos := make(chan string)
	go func() {
		defer close(caminhos)
		*erro = filepath.WalkDir(pasta, func(caminho string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if caminho != pasta && strings.HasPrefix(d.Name(), ".") {
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.IsDir() {
				caminhos <- caminho
			}
			return nil
		})
	}()
	return caminhos
}

func procurar(caminho, texto string) achado {
	a := achado{caminho: caminho}
	f, err := os.Open(caminho)
	if err != nil {
		a.err = err
		return a
	}
	defer f.Close()
	leitor := bufio.NewScanner(f)
	for n := 1; leitor.Scan(); n++ {
		if strings.Contains(leitor.Text(), texto) {
			a.linhas = append(a.linhas, fmt.Sprintf("%s:%d: %s", caminho, n, leitor.Text()))
		}
	}
	if err := leitor.Err(); err != nil {
		a.err = fmt.Errorf("%s: %w", caminho, err)
	}
	return a
}

func buscarTodos(caminhos <-chan string, texto string, n int) <-chan achado {
	achados := make(chan achado)
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := range caminhos {
				achados <- procurar(c, texto)
			}
		}()
	}
	go func() {
		wg.Wait()
		close(achados)
	}()
	return achados
}

func main() {
	n := flag.Int("n", 4, "quantos arquivos ler ao mesmo tempo")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: procurar [-n N] TEXTO PASTA")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *n < 1 {
		fmt.Fprintln(os.Stderr, "Erro: -n deve ser maior que zero")
		os.Exit(2)
	}
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}

	var erroPasta error
	var todos []achado
	for a := range buscarTodos(caminhar(flag.Arg(1), &erroPasta), flag.Arg(0), *n) {
		todos = append(todos, a)
	}
	slices.SortFunc(todos, func(a, b achado) int { return strings.Compare(a.caminho, b.caminho) })

	codigo := 0
	for _, a := range todos {
		for _, linha := range a.linhas {
			fmt.Println(linha)
		}
		if a.err != nil {
			fmt.Fprintln(os.Stderr, "Erro:", a.err)
			codigo = 1
		}
	}
	if erroPasta != nil {
		fmt.Fprintln(os.Stderr, "Erro:", erroPasta)
		codigo = 1
	}
	os.Exit(codigo)
}
