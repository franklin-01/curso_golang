package main

import (
	"fmt"

	"banco/cofre"
)

func main() {
	c := cofre.Cofre{Senha: "1234"}
	c.Aberto = true // ninguem deveria conseguir fazer isto!
	c.Itens = append(c.Itens, "joia")
	fmt.Println("Itens:", len(c.Itens))
}
