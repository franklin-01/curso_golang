package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

type Conta struct {
	Nome       string  `json:"nome"`
	Valor      float64 `json:"valor"`
	Vencimento string  `json:"vencimento"`
	Paga       bool    `json:"paga"`

	data time.Time
}

func carregar(arquivo string) ([]Conta, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, err
	}
	var contas []Conta
	if err := json.Unmarshal(dados, &contas); err != nil {
		return nil, fmt.Errorf("ler %s: %w", arquivo, err)
	}
	for i := range contas {
		contas[i].data, err = time.Parse(time.DateOnly, contas[i].Vencimento)
		if err != nil {
			return nil, fmt.Errorf("conta %s: %w", contas[i].Nome, err)
		}
	}
	return contas, nil
}

func (c Conta) diasAte(hoje time.Time) int {
	return int(c.data.Sub(hoje).Hours() / 24)
}

func situacao(dias int) string {
	switch {
	case dias < 0:
		return fmt.Sprintf("vencida ha %d dia(s)", -dias)
	case dias == 0:
		return "vence hoje"
	}
	return fmt.Sprintf("vence em %d dia(s)", dias)
}

func mostrar(contas []Conta, hoje time.Time, limite int) {
	slices.SortFunc(contas, func(a, b Conta) int {
		if !a.data.Equal(b.data) {
			return a.data.Compare(b.data)
		}
		return strings.Compare(a.Nome, b.Nome)
	})
	total := 0.0
	for _, c := range contas {
		dias := c.diasAte(hoje)
		if c.Paga || (limite >= 0 && dias > limite) {
			continue
		}
		fmt.Printf("%s  %-10s%10.2f  %s\n", c.Vencimento, c.Nome, c.Valor, situacao(dias))
		total += c.Valor
	}
	fmt.Printf("A pagar: %.2f\n", total)
}

func main() {
	arquivo := flag.String("arquivo", "contas.json", "arquivo com as contas")
	texto := flag.String("hoje", time.Now().Format(time.DateOnly), "data a considerar")
	limite := flag.Int("dias", -1, "so as que vencem em ate N dias")
	flag.Parse()

	hoje, err := time.Parse(time.DateOnly, *texto)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(2)
	}
	contas, err := carregar(*arquivo)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
	mostrar(contas, hoje, *limite)
}
