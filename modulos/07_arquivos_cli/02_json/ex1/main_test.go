package main

import (
	"encoding/json"
	"testing"
)

func TestLivro(t *testing.T) {
	dados, _ := json.Marshal(Livro{Titulo: "x", Autor: "y", Senha: "z"})
	var m map[string]any
	json.Unmarshal(dados, &m)
	if len(m) != 3 || m["titulo"] != "x" || m["autor"] != "y" || m["paginas"] != 0.0 {
		t.Errorf("um livro com autor virou %s", dados)
	}
}
