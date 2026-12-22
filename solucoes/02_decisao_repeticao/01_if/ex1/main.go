package main

import "fmt"

func main() {
	var idade int
	fmt.Print("Idade: ")
	fmt.Scan(&idade)

	if idade >= 18 {
		fmt.Println("Maior de idade")
	} else {
		fmt.Println("Menor de idade")
	}
}
