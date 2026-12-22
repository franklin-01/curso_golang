package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var ErrIncompleta = errors.New("expressao incompleta")

type Expr interface {
	Calcular(valores map[string]float64) (float64, error)
	String() string
}

type Numero float64

func (n Numero) Calcular(map[string]float64) (float64, error) { return float64(n), nil }
func (n Numero) String() string                               { return fmt.Sprint(float64(n)) }

type Variavel string

func (v Variavel) Calcular(valores map[string]float64) (float64, error) {
	valor, ok := valores[string(v)]
	if !ok {
		return 0, fmt.Errorf("variavel sem valor: %s", string(v))
	}
	return valor, nil
}

func (v Variavel) String() string { return string(v) }

type Operacao struct {
	Simbolo string
	A, B    Expr
}

func (o Operacao) Calcular(valores map[string]float64) (float64, error) {
	a, err := o.A.Calcular(valores)
	if err != nil {
		return 0, err
	}
	b, err := o.B.Calcular(valores)
	if err != nil {
		return 0, err
	}
	switch o.Simbolo {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	}
	if b == 0 {
		return 0, errors.New("divisao por zero")
	}
	return a / b, nil
}

func (o Operacao) String() string {
	return fmt.Sprintf("(%v %s %v)", o.A, o.Simbolo, o.B)
}

func ehVariavel(s string) bool {
	return strings.Trim(s, "abcdefghijklmnopqrstuvwxyz") == ""
}

// lerParte le uma expressao do comeco da lista e devolve o que sobrou.
func lerParte(partes []string) (Expr, []string, error) {
	if len(partes) == 0 {
		return nil, nil, ErrIncompleta
	}
	p, resto := partes[0], partes[1:]
	switch {
	case p == "+" || p == "-" || p == "*" || p == "/":
		a, resto, err := lerParte(resto)
		if err != nil {
			return nil, nil, err
		}
		b, resto, err := lerParte(resto)
		if err != nil {
			return nil, nil, err
		}
		return Operacao{Simbolo: p, A: a, B: b}, resto, nil
	case ehVariavel(p):
		return Variavel(p), resto, nil
	}
	n, err := strconv.ParseFloat(p, 64)
	if err != nil {
		return nil, nil, fmt.Errorf("simbolo invalido: %q", p)
	}
	return Numero(n), resto, nil
}

func Ler(texto string) (Expr, error) {
	e, resto, err := lerParte(strings.Fields(texto))
	if err != nil {
		return nil, err
	}
	if len(resto) > 0 {
		return nil, fmt.Errorf("sobrou texto: %s", strings.Join(resto, " "))
	}
	return e, nil
}

func executar(linha string, valores map[string]float64) error {
	if nome, texto, ok := strings.Cut(linha, "="); ok {
		n, err := strconv.ParseFloat(strings.TrimSpace(texto), 64)
		if err != nil {
			return fmt.Errorf("valor invalido: %q", texto)
		}
		valores[strings.TrimSpace(nome)] = n
		return nil
	}
	e, err := Ler(linha)
	if err != nil {
		return err
	}
	r, err := e.Calcular(valores)
	if err != nil {
		return err
	}
	fmt.Println(e, "=", r)
	return nil
}

func main() {
	valores := make(map[string]float64)
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		if err := executar(leitor.Text(), valores); err != nil {
			fmt.Println("Erro:", err)
		}
	}
}
