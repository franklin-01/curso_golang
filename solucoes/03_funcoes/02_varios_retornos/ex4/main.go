package main

import "fmt"

func separar(total int) (h, m, s int, ok bool) {
	if total < 0 {
		return 0, 0, 0, false
	}
	return total / 3600, total % 3600 / 60, total % 60, true
}

func formatar(total int) string {
	h, m, s, ok := separar(total)
	if !ok {
		return "tempo invalido"
	}
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

func main() {
	soma := 0
	for i := 1; ; i++ {
		var volta int
		fmt.Print("Volta: ")
		fmt.Scan(&volta)
		if volta == 0 {
			break
		}
		fmt.Printf("Volta %d: %s\n", i, formatar(volta))
		if _, _, _, ok := separar(volta); ok {
			soma += volta
		}
	}
	fmt.Println("Total:", formatar(soma))
}
