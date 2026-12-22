package main

import (
	"strings"
	"testing"
)

func TestProblemas(t *testing.T) {
	casos := map[string]string{
		"G0lang#Curso":  "",
		"Golang":        "tem menos de 8 caracteres|falta numero|falta simbolo",
		"AB#45678":      "falta letra minuscula",
		"minha#4567":    "falta letra maiuscula",
		"Paaar#4567":    "tem 3 caracteres iguais seguidos",
		"MinhaSENHA#47": "contem uma palavra proibida",
		"Ação#456":      "",
		"":              "tem menos de 8 caracteres|falta letra maiuscula|falta letra minuscula|falta numero|falta simbolo",
	}
	for senha, certo := range casos {
		if r := strings.Join(problemas(senha), "|"); r != certo {
			t.Errorf("problemas(%q):\n  devolveu %q\n  o certo  %q", senha, r, certo)
		}
	}
}
