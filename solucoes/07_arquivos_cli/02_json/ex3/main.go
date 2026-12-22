package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const arquivoPadrao = "metas.json"

type Meta struct {
	Texto string `json:"texto"`
	Feita bool   `json:"feita"`
}

func salvar(arquivo string, metas []Meta) error {
	if metas == nil {
		metas = []Meta{}
	}
	dados, err := json.MarshalIndent(metas, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(arquivo, dados, 0o644)
}

func carregar(arquivo string) ([]Meta, error) {
	dados, err := os.ReadFile(arquivo)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var metas []Meta
	if err := json.Unmarshal(dados, &metas); err != nil {
		return nil, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	return metas, nil
}

func main() {
	metas, err := carregar(arquivoPadrao)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		if leitor.Text() != "" {
			metas = append(metas, Meta{Texto: leitor.Text()})
		}
	}
	if err := salvar(arquivoPadrao, metas); err != nil {
		fmt.Println("Erro:", err)
		return
	}

	fmt.Println("Metas:", len(metas))
	for _, m := range metas {
		marca := " "
		if m.Feita {
			marca = "x"
		}
		fmt.Printf("[%s] %s\n", marca, m.Texto)
	}
}
