package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const dados = `{
  "nome": "Ana",
  "contatos": [{"tipo": "email", "valor": "ana@x"}, "sem telefone"],
  "idade": 30,
  "apelido": null
}`

func mostrar(v any, nivel int) {
	recuo := strings.Repeat("  ", nivel)
	switch x := v.(type) {
	case map[string]any:
		var chaves []string
		for c := range x {
			chaves = append(chaves, c)
		}
		slices.Sort(chaves)
		for _, c := range chaves {
			fmt.Printf("%s%s:\n", recuo, c)
			mostrar(x[c], nivel+1)
		}
	case []any:
		for _, item := range x {
			fmt.Println(recuo + "-")
			mostrar(item, nivel+1)
		}
	default:
		fmt.Printf("%s%v (%T)\n", recuo, x, x)
	}
}

func main() {
	var v any
	if err := json.Unmarshal([]byte(dados), &v); err != nil {
		fmt.Println("Erro:", err)
		return
	}
	mostrar(v, 0)
}
