package main

import (
	"fmt"
	"unicode/utf8"
)

func descrever(v any) string {
	switch x := v.(type) {
	case nil:
		return "nada"
	case int:
		return fmt.Sprintf("inteiro: %d", x)
	case string:
		return fmt.Sprintf("texto com %d letras: %q", utf8.RuneCountInString(x), x)
	case bool:
		if x {
			return "verdadeiro"
		}
		return "falso"
	case []int:
		return fmt.Sprintf("lista com %d numeros", len(x))
	default:
		return fmt.Sprintf("desconhecido: %T", x)
	}
}

func main() {
	for _, v := range []any{7, "ola", true, []int{4, 5}, nil, 2.5} {
		fmt.Println(descrever(v))
	}
}
