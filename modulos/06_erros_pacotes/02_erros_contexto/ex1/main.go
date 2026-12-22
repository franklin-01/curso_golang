package main

import (
	"errors"
	"fmt"
)

func comprar(estoque map[string]int, produto string) error {
	if estoque[produto] == 0 {
		return errors.New("produto esgotado")
	}
	estoque[produto]--
	return nil
}

func main() {
	estoque := map[string]int{"caneta": 1}
	for _, produto := range []string{"caneta", "caderno"} {
		err := comprar(estoque, produto)
		if err != nil && err.Error() == "produto esgotado" {
			fmt.Printf("%s: avisaremos quando chegar\n", produto)
			continue
		}
		fmt.Println(produto, "comprada")
	}
}
