package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Time struct {
	Nome                               string
	Pontos, Jogos                      int
	Vitorias, Empates, Derrotas, Saldo int
}

type Jogo struct {
	Casa, Fora         string
	GolsCasa, GolsFora int
}

func lerJogo(linha string) (Jogo, bool) {
	p := strings.Fields(linha)
	if len(p) != 5 || p[2] != "x" || p[0] == p[4] {
		return Jogo{}, false
	}
	casa, err1 := strconv.Atoi(p[1])
	fora, err2 := strconv.Atoi(p[3])
	if err1 != nil || err2 != nil || casa < 0 || fora < 0 {
		return Jogo{}, false
	}
	return Jogo{Casa: p[0], Fora: p[4], GolsCasa: casa, GolsFora: fora}, true
}

func registrar(tabela map[string]Time, nome string, feitos, sofridos int) {
	t := tabela[nome]
	t.Nome = nome
	t.Jogos++
	t.Saldo += feitos - sofridos
	switch {
	case feitos > sofridos:
		t.Vitorias++
		t.Pontos += 3
	case feitos == sofridos:
		t.Empates++
		t.Pontos++
	default:
		t.Derrotas++
	}
	tabela[nome] = t
}

func classificar(tabela map[string]Time) []Time {
	var lista []Time
	for _, t := range tabela {
		lista = append(lista, t)
	}
	slices.SortFunc(lista, func(a, b Time) int {
		if a.Pontos != b.Pontos {
			return b.Pontos - a.Pontos
		}
		if a.Saldo != b.Saldo {
			return b.Saldo - a.Saldo
		}
		return strings.Compare(a.Nome, b.Nome)
	})
	return lista
}

func main() {
	leitor := bufio.NewScanner(os.Stdin)
	tabela := make(map[string]Time)
	ignoradas := 0
	for leitor.Scan() {
		jogo, ok := lerJogo(leitor.Text())
		if !ok {
			ignoradas++
			continue
		}
		registrar(tabela, jogo.Casa, jogo.GolsCasa, jogo.GolsFora)
		registrar(tabela, jogo.Fora, jogo.GolsFora, jogo.GolsCasa)
	}

	fmt.Println("Time       P  J  V  E  D  SG")
	for _, t := range classificar(tabela) {
		fmt.Printf("%-10s%2d%3d%3d%3d%3d%4d\n",
			t.Nome, t.Pontos, t.Jogos, t.Vitorias, t.Empates, t.Derrotas, t.Saldo)
	}
	fmt.Println("Linhas ignoradas:", ignoradas)
}
