package medida_test

import (
	"fmt"

	"medida"
)

func ExampleTexto() {
	fmt.Println(medida.Texto(90))
	fmt.Println(medida.Texto(45))
}
