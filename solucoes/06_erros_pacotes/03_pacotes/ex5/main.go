package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lanchonete/cardapio"
	"lanchonete/internal/moeda"
	"lanchonete/pedido"
)

func adicionar(p *pedido.Pedido, linha string) error {
	partes := strings.Fields(linha)
	if len(partes) != 2 {
		return fmt.Errorf("linha invalida: %q", linha)
	}
	n, err := strconv.Atoi(partes[1])
	if err != nil {
		return fmt.Errorf("numero invalido: %q", partes[1])
	}
	return p.Adicionar(partes[0], n)
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	p := pedido.Novo()
	mostrarCardapio := false
	for leitor.Scan() {
		if err := adicionar(p, leitor.Text()); err != nil {
			fmt.Println("Erro:", err)
			if errors.Is(err, cardapio.ErrProduto) {
				mostrarCardapio = true
			}
		}
	}

	for _, i := range p.Itens() {
		fmt.Printf("%d x %s = %s\n", i.Quantidade, i.Produto, moeda.Formatar(i.Subtotal))
	}
	fmt.Println("Total:", moeda.Formatar(p.Total()))
	if mostrarCardapio {
		fmt.Println("Temos:", strings.Join(cardapio.Produtos(), ", "))
	}
}
