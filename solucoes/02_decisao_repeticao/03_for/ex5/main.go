package main

import "fmt"

func main() {
	var alunos int
	fmt.Print("Quantos alunos: ")
	fmt.Scan(&alunos)

	if alunos <= 0 {
		fmt.Println("Nenhuma nota")
	} else {
		soma, maior, menor := 0.0, 0.0, 0.0
		aprovados := 0
		for i := 1; i <= alunos; i++ {
			var nota float64
			fmt.Printf("Nota %d: ", i)
			fmt.Scan(&nota)

			soma += nota
			if i == 1 || nota > maior {
				maior = nota
			}
			if i == 1 || nota < menor {
				menor = nota
			}
			if nota >= 7 {
				aprovados++
			}
		}

		media := soma / float64(alunos)
		porcentagem := float64(aprovados) / float64(alunos) * 100
		turma := "fraca"
		switch {
		case media >= 8:
			turma = "otima"
		case media >= 5:
			turma = "regular"
		}

		fmt.Printf("Media: %.2f\n", media)
		fmt.Printf("Maior: %.2f\n", maior)
		fmt.Printf("Menor: %.2f\n", menor)
		fmt.Printf("Aprovados: %d (%.1f%%)\n", aprovados, porcentagem)
		fmt.Println("Turma:", turma)
	}
}
