package main

import (
	"fmt"

	"exemplo.com/conversor/temperatura"
)

func main() {
	var c float64
	if _, err := fmt.Scan(&c); err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Printf("%.1f F\n", temperatura.ParaFahrenheit(c))
}
