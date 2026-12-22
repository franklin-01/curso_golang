package main

import (
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
)

type Numero interface {
	~int | ~float64
}

func Agrupar[K comparable, T any](lista []T, chave func(T) K) map[K][]T {
	grupos := make(map[K][]T)
	for _, item := range lista {
		k := chave(item)
		grupos[k] = append(grupos[k], item)
	}
	return grupos
}

func SomarPor[T any, N Numero](lista []T, valor func(T) N) N {
	var soma N
	for _, item := range lista {
		soma += valor(item)
	}
	return soma
}

func Chaves[K cmp.Ordered, V any](m map[K]V) []K {
	chaves := make([]K, 0, len(m))
	for k := range m {
		chaves = append(chaves, k)
	}
	slices.Sort(chaves)
	return chaves
}

type Venda struct {
	Vendedor string  `json:"vendedor"`
	Mes      int     `json:"mes"`
	Valor    float64 `json:"valor"`
}

func resumir[K cmp.Ordered](w io.Writer, vendas []Venda, chave func(Venda) K) {
	grupos := Agrupar(vendas, chave)
	for _, k := range Chaves(grupos) {
		total := SomarPor(grupos[k], func(v Venda) float64 { return v.Valor })
		fmt.Fprintf(w, "%v: %d venda(s), %.2f\n", k, len(grupos[k]), total)
	}
}

func main() {
	por := flag.String("por", "vendedor", "vendedor ou mes")
	flag.Parse()
	if *por != "vendedor" && *por != "mes" {
		fmt.Fprintf(os.Stderr, "Erro: campo invalido: %q\n", *por)
		os.Exit(2)
	}

	var vendas []Venda
	dados, err := os.ReadFile("vendas.json")
	if err == nil {
		err = json.Unmarshal(dados, &vendas)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}

	if *por == "mes" {
		resumir(os.Stdout, vendas, func(v Venda) int { return v.Mes })
		return
	}
	resumir(os.Stdout, vendas, func(v Venda) string { return v.Vendedor })
}
