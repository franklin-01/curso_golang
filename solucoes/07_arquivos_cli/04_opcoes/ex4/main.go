package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Cidade struct {
	Nome      string `json:"nome"`
	Estado    string `json:"estado"`
	Populacao int    `json:"populacao"`
}

func carregar(arquivo string) ([]Cidade, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, err
	}
	var lista []Cidade
	if err := json.Unmarshal(dados, &lista); err != nil {
		return nil, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	return lista, nil
}

func filtrar(lista []Cidade, estado string, minimo int) []Cidade {
	resultado := []Cidade{}
	for _, c := range lista {
		if estado != "" && !strings.EqualFold(c.Estado, estado) {
			continue
		}
		if c.Populacao >= minimo {
			resultado = append(resultado, c)
		}
	}
	return resultado
}

func ordenar(lista []Cidade, ordem string) {
	slices.SortFunc(lista, func(a, b Cidade) int {
		if ordem == "populacao" && a.Populacao != b.Populacao {
			return b.Populacao - a.Populacao
		}
		return strings.Compare(a.Nome, b.Nome)
	})
}

func mostrar(lista []Cidade, formato string) error {
	if formato == "json" {
		dados, err := json.MarshalIndent(lista, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(dados))
		return nil
	}
	total := 0
	for _, c := range lista {
		fmt.Printf("%-20s %s%11d\n", c.Nome, c.Estado, c.Populacao)
		total += c.Populacao
	}
	fmt.Printf("Total: %d cidade(s), %d habitantes\n", len(lista), total)
	return nil
}

func sair(codigo int, err error) {
	fmt.Fprintln(os.Stderr, "Erro:", err)
	os.Exit(codigo)
}

func main() {
	arquivo := flag.String("arquivo", "cidades.json", "arquivo com os dados")
	estado := flag.String("estado", "", "so as cidades deste estado")
	minimo := flag.Int("min", 0, "populacao minima")
	ordem := flag.String("ordem", "nome", "nome ou populacao")
	formato := flag.String("formato", "texto", "texto ou json")
	flag.Parse()

	if *ordem != "nome" && *ordem != "populacao" {
		sair(2, fmt.Errorf("ordem invalida: %q", *ordem))
	}
	if *formato != "texto" && *formato != "json" {
		sair(2, fmt.Errorf("formato invalido: %q", *formato))
	}
	lista, err := carregar(*arquivo)
	if err != nil {
		sair(1, err)
	}
	lista = filtrar(lista, *estado, *minimo)
	ordenar(lista, *ordem)
	if err := mostrar(lista, *formato); err != nil {
		sair(1, err)
	}
}
