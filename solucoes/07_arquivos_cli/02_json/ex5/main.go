package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"estoque/deposito"
)

const arquivo = "estoque.json"

func listar(d *deposito.Deposito) {
	lista := d.Listar()
	if len(lista) == 0 {
		fmt.Println("Estoque vazio")
	}
	for _, i := range lista {
		fmt.Printf("%s: %d\n", i.Produto, i.Quantidade)
	}
}

func executar(d *deposito.Deposito, linha string) error {
	p := strings.Fields(linha)
	if len(p) == 1 && p[0] == "listar" {
		listar(d)
		return nil
	}
	if len(p) != 3 || (p[0] != "entrar" && p[0] != "sair") {
		return errors.New("comando invalido")
	}
	n, err := strconv.Atoi(p[2])
	if err != nil || n <= 0 {
		return fmt.Errorf("quantidade invalida: %q", p[2])
	}

	var nova int
	if p[0] == "entrar" {
		nova = d.Entrar(p[1], n)
	} else if nova, err = d.Sair(p[1], n); err != nil {
		return err
	}
	fmt.Printf("%s: %d\n", p[1], nova)
	return nil
}

func main() {
	d, err := deposito.Carregar(arquivo)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		if err := executar(d, leitor.Text()); err != nil {
			fmt.Println("Erro:", err)
		}
	}
	if err := d.Salvar(arquivo); err != nil {
		fmt.Println("Erro:", err)
	}
}
