package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
)

func mostrar(caminho, texto string) {
	if caminho == "" {
		caminho = "."
	}
	fmt.Println(caminho, "=", texto)
}

func achatar(caminho string, v any) {
	switch x := v.(type) {
	case map[string]any:
		if len(x) == 0 {
			mostrar(caminho, "{}")
		}
		var chaves []string
		for c := range x {
			chaves = append(chaves, c)
		}
		slices.Sort(chaves)
		for _, c := range chaves {
			novo := c
			if caminho != "" {
				novo = caminho + "." + c
			}
			achatar(novo, x[c])
		}
	case []any:
		if len(x) == 0 {
			mostrar(caminho, "[]")
		}
		for i, item := range x {
			achatar(fmt.Sprintf("%s[%d]", caminho, i), item)
		}
	case nil:
		mostrar(caminho, "null")
	case string:
		mostrar(caminho, fmt.Sprintf("%q", x))
	default:
		mostrar(caminho, fmt.Sprint(x))
	}
}

func ler() ([]byte, error) {
	if len(os.Args) > 1 {
		return os.ReadFile(os.Args[1])
	}
	return io.ReadAll(os.Stdin)
}

func main() {
	dados, err := ler()
	var v any
	if err == nil {
		err = json.Unmarshal(dados, &v)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
	achatar("", v)
}
