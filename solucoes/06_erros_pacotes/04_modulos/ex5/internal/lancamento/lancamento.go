// Package lancamento le as receitas e as despesas da casa.
package lancamento

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Tipo diz se o dinheiro entrou ou saiu.
type Tipo string

// Os tipos de lancamento.
const (
	Receita Tipo = "receita"
	Despesa Tipo = "despesa"
)

// Lancamento e um movimento de dinheiro, em centavos.
type Lancamento struct {
	Tipo      Tipo
	Categoria string
	Valor     int
}

// Ler interpreta uma linha no formato TIPO;CATEGORIA;CENTAVOS.
func Ler(linha string) (Lancamento, error) {
	partes := strings.Split(linha, ";")
	if len(partes) != 3 {
		return Lancamento{}, errors.New("formato invalido")
	}
	for i := range partes {
		partes[i] = strings.TrimSpace(partes[i])
	}
	tipo := Tipo(partes[0])
	if tipo != Receita && tipo != Despesa {
		return Lancamento{}, fmt.Errorf("tipo invalido: %q", partes[0])
	}
	valor, err := strconv.Atoi(partes[2])
	if err != nil || valor <= 0 {
		return Lancamento{}, fmt.Errorf("valor invalido: %q", partes[2])
	}
	return Lancamento{Tipo: tipo, Categoria: partes[1], Valor: valor}, nil
}

// LerTodos le todas as linhas. As que tem problema viram erros, com o
// numero da linha, e nao interrompem a leitura.
func LerTodos(leitor *bufio.Scanner) ([]Lancamento, []error) {
	var lista []Lancamento
	var erros []error
	for numero := 1; leitor.Scan(); numero++ {
		if strings.TrimSpace(leitor.Text()) == "" {
			continue
		}
		l, err := Ler(leitor.Text())
		if err != nil {
			erros = append(erros, fmt.Errorf("linha %d: %w", numero, err))
			continue
		}
		lista = append(lista, l)
	}
	return lista, erros
}
