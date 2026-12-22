package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type aluno struct {
	nome  string
	notas []float64
}

func media(a aluno) float64 {
	soma := 0.0
	for _, n := range a.notas {
		soma += n
	}
	return soma / float64(len(a.notas))
}

func lerAluno(linha string) (aluno, error) {
	nome, resto, ok := strings.Cut(linha, ":")
	if !ok {
		return aluno{}, errors.New("formato invalido")
	}
	a := aluno{nome: strings.TrimSpace(nome)}
	for _, texto := range strings.Fields(resto) {
		n, err := strconv.ParseFloat(texto, 64)
		if err != nil {
			return aluno{}, fmt.Errorf("nota invalida: %q", texto)
		}
		a.notas = append(a.notas, n)
	}
	if len(a.notas) == 0 {
		return aluno{}, errors.New("sem notas")
	}
	return a, nil
}

func linhaDoRelatorio(a aluno) string {
	situacao := "reprovado"
	if media(a) >= 7 {
		situacao = "aprovado"
	}
	return fmt.Sprintf("%-10s%6.2f  %s", a.nome, media(a), situacao)
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	for leitor.Scan() {
		a, err := lerAluno(leitor.Text())
		if err != nil {
			fmt.Println("Erro:", err)
			continue
		}
		fmt.Println(linhaDoRelatorio(a))
	}
}
