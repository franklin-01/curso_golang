package main

import "fmt"

func descrever(v any) string {
	switch x := v.(type) {
	case int:
		return fmt.Sprintf("inteiro: %d", x)
	// Acrescente os outros casos.
	default:
		return "?"
	}
}

func main() {
	for _, v := range []any{7, "ola", true, []int{4, 5}, nil, 2.5} {
		fmt.Println(descrever(v))
	}
}
