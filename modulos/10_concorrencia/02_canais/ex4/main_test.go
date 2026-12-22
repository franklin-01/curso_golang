package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestContagem(t *testing.T) {
	texto := strings.Repeat("Um, dois!\n\n ... três um.\n", 500)
	r := contar(separar(lerLinhas(strings.NewReader(texto)), 5))
	if fmt.Sprint(r) != "map[dois:500 três:500 um:1000]" {
		t.Errorf("a contagem deu %v", r)
	}
}
