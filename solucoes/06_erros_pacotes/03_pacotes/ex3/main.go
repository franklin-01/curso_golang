package main

import (
	"fmt"

	"banco/cofre"
)

func avisar(err error) {
	if err != nil {
		fmt.Println("Erro:", err)
	}
}

func main() {
	c := cofre.Novo("1234")
	avisar(c.Guardar("joia"))
	avisar(c.Abrir("0000"))
	avisar(c.Abrir("1234"))
	avisar(c.Guardar("joia"))
	fmt.Println("Itens:", c.Quantidade())
}
