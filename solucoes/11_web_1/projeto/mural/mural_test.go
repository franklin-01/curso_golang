package mural_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"exemplo.com/mural/mural"
)

func TestValidar(t *testing.T) {
	casos := []struct {
		nome, autor, texto string
		erros              map[string]string
	}{
		{"certo", " Ana ", "oi", map[string]string{}},
		{"sem autor", " ", "oi", map[string]string{"autor": "campo obrigatorio"}},
		{"os dois", "", "", map[string]string{"autor": "campo obrigatorio", "texto": "campo obrigatorio"}},
		{"autor longo", strings.Repeat("a", 31), "oi", map[string]string{"autor": "maximo de 30 caracteres"}},
		{"texto no limite", "Ana", strings.Repeat("a", 300), map[string]string{}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, err := mural.Validar(c.autor, c.texto)
			var erros mural.Erros
			errors.As(err, &erros)
			porCampo := erros.PorCampo()
			if len(porCampo) != len(c.erros) || porCampo["autor"] != c.erros["autor"] || porCampo["texto"] != c.erros["texto"] {
				t.Errorf("os erros foram %v; esperado %v", porCampo, c.erros)
			}
		})
	}
}

func TestArquivo(t *testing.T) {
	nome := filepath.Join(t.TempDir(), "m.json")
	a, err := mural.Abrir(nome)
	if err != nil {
		t.Fatal(err)
	}
	for _, texto := range []string{"um", "dois", "tres"} {
		if _, err := a.Incluir(mural.Recado{Autor: "Ana", Texto: texto}); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.Apagar(3); err != nil {
		t.Fatal(err)
	}
	if a, err = mural.Abrir(nome); err != nil {
		t.Fatal(err)
	}
	r, total, err := a.Listar("", 1, 1)
	if err != nil || total != 2 || len(r) != 1 || r[0].Texto != "dois" {
		t.Errorf("Listar = %+v, %d, %v; esperado so \"dois\", de 2", r, total, err)
	}
	if novo, _ := a.Incluir(mural.Recado{}); novo.ID != 4 {
		t.Errorf("o novo ID e %d; esperado 4", novo.ID)
	}
	if err := a.Apagar(99); !errors.Is(err, mural.ErrNaoExiste) {
		t.Errorf("Apagar(99) = %v; esperado ErrNaoExiste", err)
	}
}
