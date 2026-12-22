package main

import (
	"errors"
	"fmt"
)

var ErrEsgotado = errors.New("produto esgotado")

func comprar(estoque map[string]int, produto string) error {
	if estoque[produto] == 0 {
		return ErrEsgotado
	}
	estoque[produto]--
	return nil
}

func main() {
	estoque := map[string]int{"caneta": 1}
	for _, produto := range []string{"caneta", "caderno"} {
		err := comprar(estoque, produto)
		if errors.Is(err, ErrEsgotado) {
			fmt.Printf("%s: avisaremos quando chegar\n", produto)
			continue
		}
		fmt.Println(produto, "comprada")
	}
}
