package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

const uso = `Uso:
  notas adicionar NOME NOTA
  notas media NOME
  notas listar
  notas remover NOME`

var ErrUso = errors.New("uso incorreto")

func nomeDoArquivo() string {
	if arquivo := os.Getenv("NOTAS_ARQUIVO"); arquivo != "" {
		return arquivo
	}
	return "notas.json"
}

func carregar(arquivo string) (map[string][]float64, error) {
	notas := make(map[string][]float64)
	dados, err := os.ReadFile(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return notas, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(dados, &notas); err != nil {
		return nil, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	return notas, nil
}

func salvar(arquivo string, notas map[string][]float64) error {
	dados, err := json.MarshalIndent(notas, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(arquivo, dados, 0o644)
}

func media(notas []float64) float64 {
	if len(notas) == 0 {
		return 0
	}
	soma := 0.0
	for _, n := range notas {
		soma += n
	}
	return soma / float64(len(notas))
}

func listar(notas map[string][]float64) {
	var nomes []string
	for nome := range notas {
		nomes = append(nomes, nome)
	}
	slices.Sort(nomes)
	for _, nome := range nomes {
		var textos []string
		for _, n := range notas[nome] {
			textos = append(textos, fmt.Sprintf("%.1f", n))
		}
		fmt.Printf("%-12s %s  media %.2f\n", nome, strings.Join(textos, " "), media(notas[nome]))
	}
}

func adicionar(arquivo string, notas map[string][]float64, nome, texto string) error {
	nota, err := strconv.ParseFloat(texto, 64)
	if err != nil || !(nota >= 0 && nota <= 10) {
		return fmt.Errorf("nota invalida: %q", texto)
	}
	notas[nome] = append(notas[nome], nota)
	if err := salvar(arquivo, notas); err != nil {
		return err
	}
	fmt.Printf("%s: %d nota(s), media %.2f\n", nome, len(notas[nome]), media(notas[nome]))
	return nil
}

func executar(args []string) error {
	if len(args) == 0 {
		return ErrUso
	}
	arquivo := nomeDoArquivo()
	notas, err := carregar(arquivo)
	if err != nil {
		return err
	}
	comando := args[0]
	switch {
	case comando == "adicionar" && len(args) == 3:
		return adicionar(arquivo, notas, args[1], args[2])
	case comando == "listar" && len(args) == 1:
		listar(notas)
		return nil
	case (comando == "media" || comando == "remover") && len(args) == 2:
		nome := args[1]
		lista, ok := notas[nome]
		if !ok {
			return fmt.Errorf("aluno nao encontrado: %s", nome)
		}
		if comando == "media" {
			fmt.Printf("%.2f\n", media(lista))
			return nil
		}
		delete(notas, nome)
		return salvar(arquivo, notas)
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
