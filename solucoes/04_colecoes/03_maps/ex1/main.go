package main

import "fmt"

func main() {
	precos := map[string]float64{
		"cafe": 15.5,
		"pao":  8,
	}

	precos["bolo"] = 22.5
	precos["pao"] = 9

	fmt.Println("Bolo:", precos["bolo"])
	fmt.Println("Pao:", precos["pao"])
	fmt.Println("Produtos:", len(precos))
}
