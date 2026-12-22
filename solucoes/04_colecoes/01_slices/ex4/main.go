package main

import "fmt"

func media(valores []float64) float64 {
	if len(valores) == 0 {
		return 0
	}
	soma := 0.0
	for _, v := range valores {
		soma += v
	}
	return soma / float64(len(valores))
}

func filtrar(valores []float64, condicao func(float64) bool) []float64 {
	var resultado []float64
	for _, v := range valores {
		if condicao(v) {
			resultado = append(resultado, v)
		}
	}
	return resultado
}

func main() {
	var temperaturas []float64
	for {
		var t float64
		fmt.Print("Temperatura: ")
		fmt.Scan(&t)
		if t == -999 {
			break
		}
		temperaturas = append(temperaturas, t)
	}

	if len(temperaturas) == 0 {
		fmt.Println("Nenhuma temperatura")
		return
	}

	m := media(temperaturas)
	fmt.Printf("Media: %.2f\n", m)
	fmt.Println("Acima da media:", filtrar(temperaturas, func(t float64) bool { return t > m }))
	fmt.Println("Negativas:", filtrar(temperaturas, func(t float64) bool { return t < 0 }))
}
