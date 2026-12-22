package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Filme struct {
	Titulo string   `json:"titulo"`
	Ano    int      `json:"ano"`
	Temas  []string `json:"temas,omitempty"`
}

func carregar(arquivo string) ([]Filme, error) {
	dados, err := os.ReadFile(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var filmes []Filme
	if err := json.Unmarshal(dados, &filmes); err != nil {
		return nil, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	return filmes, nil
}

func salvar(arquivo string, filmes []Filme) error {
	dados, err := json.MarshalIndent(filmes, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(arquivo, dados, 0o644)
}

func main() {
	filmes, err := carregar("filmes.json")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println("Filmes guardados:", len(filmes))

	filmes = append(filmes,
		Filme{Titulo: "O Mar", Ano: 1998, Temas: []string{"viagem", "familia"}},
		Filme{Titulo: "Neblina", Ano: 2020})
	if err := salvar("filmes.json", filmes); err != nil {
		fmt.Println("Erro:", err)
	}
}
