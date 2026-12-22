package main

import "fmt"

func barra(valor int) string {
	texto := ""
	for range valor / 10 {
		texto += "*"
	}
	return texto
}

func indiceDoMaior(valores []int) int {
	indice := -1
	for i, v := range valores {
		if indice == -1 || v > valores[indice] {
			indice = i
		}
	}
	return indice
}

func total(valores []int) int {
	soma := 0
	for _, v := range valores {
		soma += v
	}
	return soma
}

func ler() (nomes []string, vendas []int) {
	for {
		var nome string
		fmt.Print("Vendedor: ")
		fmt.Scan(&nome)
		if nome == "fim" {
			return nomes, vendas
		}
		var valor int
		fmt.Scan(&valor)
		nomes = append(nomes, nome)
		vendas = append(vendas, valor)
	}
}

func main() {
	nomes, vendas := ler()
	if len(nomes) == 0 {
		fmt.Println("Nenhuma venda")
		return
	}

	for i, nome := range nomes {
		fmt.Printf("%-10s%s %d\n", nome, barra(vendas[i]), vendas[i])
	}
	soma := total(vendas)
	fmt.Println("Total:", soma)
	fmt.Println("Melhor:", nomes[indiceDoMaior(vendas)])

	media := float64(soma) / float64(len(vendas))
	abaixo := ""
	for i, v := range vendas {
		if float64(v) < media {
			abaixo += " " + nomes[i]
		}
	}
	if abaixo == "" {
		abaixo = " ninguem"
	}
	fmt.Println("Abaixo da media:" + abaixo)
}
