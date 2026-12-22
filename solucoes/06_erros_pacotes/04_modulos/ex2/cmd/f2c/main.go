package main

import (
	"fmt"

	"exemplo.com/conversor/temperatura"
)

func main() {
	var f float64
	if _, err := fmt.Scan(&f); err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Printf("%.1f C\n", temperatura.ParaCelsius(f))
}
