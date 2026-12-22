package main

import (
	"encoding/json"
	"fmt"
)

type Livro struct {
	Titulo  string
	Paginas int
	Senha   string
}

func main() {
	l := Livro{Titulo: "Iracema", Paginas: 120, Senha: "abc"}
	dados, err := json.Marshal(l)
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}
	fmt.Println(string(dados))
}
