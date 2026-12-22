package main

import (
	"encoding/json"
	"fmt"
)

type Livro struct {
	Titulo  string `json:"titulo"`
	Autor   string `json:"autor,omitempty"`
	Paginas int    `json:"paginas"`
	Senha   string `json:"-"`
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
