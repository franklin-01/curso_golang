package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Prato struct {
	Nome       string  `json:"nome"`
	Preco      float64 `json:"preco"`
	Disponivel bool    `json:"disponivel"`
}

func carregar(arquivo string) ([]Prato, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, err
	}
	var pratos []Prato
	if err := json.Unmarshal(dados, &pratos); err != nil {
		return nil, err
	}
	return pratos, nil
}

func main() {
	pratos, err := carregar("cardapio.json")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	disponiveis := 0
	for _, p := range pratos {
		if p.Disponivel {
			fmt.Printf("%s: R$ %.2f\n", p.Nome, p.Preco)
			disponiveis++
		}
	}
	fmt.Printf("Disponiveis: %d de %d\n", disponiveis, len(pratos))
}
