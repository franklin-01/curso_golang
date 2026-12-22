package main

import "fmt"

func main() {
	encontrados := 0
	for i := 1; i <= 10; i++ {
		if i > 6 {
			encontrados++
		}
	}
	fmt.Println("Encontrados:", encontrados)
}
