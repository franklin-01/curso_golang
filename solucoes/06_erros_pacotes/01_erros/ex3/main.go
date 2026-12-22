package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Produto struct {
	Nome  string
	Preco float64
}

func lerProduto(linha string) (Produto, error) {
	partes := strings.Split(linha, ";")
	if len(partes) != 2 {
		return Produto{}, errors.New("formato invalido")
	}
	nome, texto := strings.TrimSpace(partes[0]), strings.TrimSpace(partes[1])
	if nome == "" {
		return Produto{}, errors.New("nome vazio")
	}
	preco, err := strconv.ParseFloat(texto, 64)
	if err != nil || preco < 0 {
		return Produto{}, fmt.Errorf("preco invalido: %q", texto)
	}
	return Produto{Nome: nome, Preco: preco}, nil
}

func lerLista(linhas []string) ([]Produto, error) {
	var lista []Produto
	for i, linha := range linhas {
		p, err := lerProduto(linha)
		if err != nil {
			return nil, fmt.Errorf("linha %d: %v", i+1, err)
		}
		lista = append(lista, p)
	}
	return lista, nil
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	var linhas []string
	for leitor.Scan() {
		linhas = append(linhas, leitor.Text())
	}
	lista, err := lerLista(linhas)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println("Produtos:", len(lista))
}
