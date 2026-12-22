package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var ErrItemDesconhecido = errors.New("item desconhecido")

type ErroFalta struct {
	Item  string
	Tem   int
	Pediu int
}

func (e *ErroFalta) Error() string {
	return fmt.Sprintf("faltam %d de %s", e.Pediu-e.Tem, e.Item)
}

type Almoxarifado struct {
	itens map[string]int
}

func Novo() *Almoxarifado {
	return &Almoxarifado{itens: make(map[string]int)}
}

func (a *Almoxarifado) Guardar(item string, n int) {
	a.itens[item] += n
}

func (a *Almoxarifado) Retirar(item string, n int) error {
	tem, ok := a.itens[item]
	if !ok {
		return fmt.Errorf("retirar: %w", ErrItemDesconhecido)
	}
	if n > tem {
		return fmt.Errorf("retirar: %w", &ErroFalta{Item: item, Tem: tem, Pediu: n})
	}
	a.itens[item] = tem - n
	return nil
}

func (a *Almoxarifado) Tipos() int {
	return len(a.itens)
}

func retirar(a *Almoxarifado, item string, n int) {
	err := a.Retirar(item, n)
	var falta *ErroFalta
	switch {
	case err == nil:
		fmt.Printf("Retirado: %d %s\n", n, item)
	case errors.Is(err, ErrItemDesconhecido):
		fmt.Println("Cadastre o item", item)
	case errors.As(err, &falta):
		fmt.Printf("Compre %d %s\n", falta.Pediu-falta.Tem, item)
		a.Retirar(item, falta.Tem) // nao falha: retira o que ha
	default:
		fmt.Println("Erro:", err)
	}
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	a := Novo()
	for leitor.Scan() {
		p := strings.Fields(leitor.Text())
		if len(p) != 3 {
			continue
		}
		n, err := strconv.Atoi(p[2])
		if err != nil {
			fmt.Println("Erro:", err)
			continue
		}
		if p[0] == "guardar" {
			a.Guardar(p[1], n)
		} else {
			retirar(a, p[1], n)
		}
	}
	fmt.Println("Tipos de item:", a.Tipos())
}
