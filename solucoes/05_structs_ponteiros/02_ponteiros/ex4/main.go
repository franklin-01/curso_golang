package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Conta struct {
	Dono  string
	Saldo int
}

func buscar(contas []Conta, dono string) *Conta {
	for i := range contas {
		if contas[i].Dono == dono {
			return &contas[i]
		}
	}
	return nil
}

func transferir(origem, destino *Conta, valor int) string {
	if origem == nil || destino == nil {
		return "conta nao encontrada"
	}
	if valor < 1 {
		return "valor invalido"
	}
	if valor > origem.Saldo {
		return "saldo insuficiente"
	}
	origem.Saldo -= valor
	destino.Saldo += valor
	return ""
}

func main() {
	contas := []Conta{{"Ana", 100}, {"Rui", 50}, {"Bia", 0}}
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		p := strings.Fields(leitor.Text())
		if len(p) != 3 {
			continue
		}
		valor, _ := strconv.Atoi(p[2])
		motivo := transferir(buscar(contas, p[0]), buscar(contas, p[1]), valor)
		if motivo != "" {
			fmt.Printf("Recusada (%s): %s\n", leitor.Text(), motivo)
		}
	}
	for _, c := range contas {
		fmt.Println(c.Dono, c.Saldo)
	}
}
