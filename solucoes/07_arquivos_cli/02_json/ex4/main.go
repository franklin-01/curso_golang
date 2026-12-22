package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Item struct {
	Produto string `json:"produto"`
	Valor   int    `json:"valor"`
}

type Vendedor struct {
	Nome  string `json:"vendedor"`
	Total int    `json:"total"`
	Itens []Item `json:"itens"`
}

func lerLinha(linha string) (string, Item, error) {
	p := strings.Split(linha, ";")
	if len(p) != 3 {
		return "", Item{}, errors.New("formato invalido")
	}
	valor, err := strconv.Atoi(p[2])
	if err != nil {
		return "", Item{}, fmt.Errorf("valor invalido: %q", p[2])
	}
	return p[0], Item{Produto: p[1], Valor: valor}, nil
}

func lerCSV(arquivo string) ([]Vendedor, error) {
	f, err := os.Open(arquivo)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	porNome := make(map[string]*Vendedor)
	leitor := bufio.NewScanner(f)
	leitor.Scan() // cabecalho
	for numero := 2; leitor.Scan(); numero++ {
		nome, item, err := lerLinha(leitor.Text())
		if err != nil {
			return nil, fmt.Errorf("linha %d: %w", numero, err)
		}
		v, ok := porNome[nome]
		if !ok {
			v = &Vendedor{Nome: nome}
			porNome[nome] = v
		}
		v.Total += item.Valor
		v.Itens = append(v.Itens, item)
	}

	lista := []Vendedor{}
	for _, v := range porNome {
		lista = append(lista, *v)
	}
	slices.SortFunc(lista, func(a, b Vendedor) int {
		return strings.Compare(a.Nome, b.Nome)
	})
	return lista, leitor.Err()
}

func converter(origem, destino string) (int, error) {
	vendedores, err := lerCSV(origem)
	if err != nil {
		return 0, err
	}
	dados, err := json.MarshalIndent(vendedores, "", "  ")
	if err != nil {
		return 0, err
	}
	return len(vendedores), os.WriteFile(destino, dados, 0o644)
}

func main() {
	n, err := converter("vendas.csv", "vendas.json")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println("Vendedores:", n)
}
