package medida_test

import (
	"fmt"

	"medida"
)

func ExampleTexto() {
	fmt.Println(medida.Texto(90))
	fmt.Println(medida.Texto(45))
	// Output:
	// 1h30
	// 45min
}

func ExampleDuracao_Somar() {
	fmt.Println(medida.Duracao(50).Somar(25))
	// Output: 1h15
}
