package main

import "fmt"

func main() {
	const biblioteca = "BIBLIOTECA GO"

	titulo := "Vidas Secas"
	autor := "Graciliano Ramos"
	paginas := 176
	nota := 4.7
	emprestado := false

	// ficha
	fmt.Println("+---", biblioteca, "---+")
	fmt.Print("Titulo:\t")
	fmt.Println(titulo)
	fmt.Print("Autor:\t")
	fmt.Println(autor)
	fmt.Print("Paginas:\t")
	fmt.Println(paginas)
	fmt.Print("Nota:\t")
	fmt.Println(nota)
	fmt.Print("Emprestado:\t")
	fmt.Println(emprestado)
	fmt.Println()

	// informacoes calculadas
	codigo := titulo + "-176"
	fmt.Println("Codigo:", codigo)
	fmt.Println("Letras no titulo:", len(titulo))
	fmt.Println("Estrelas:", int(nota))

	// emprestimo
	emprestado = true
	fmt.Println("Emprestado:", emprestado)
}
