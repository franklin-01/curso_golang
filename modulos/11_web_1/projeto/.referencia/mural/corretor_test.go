package mural_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"exemplo.com/mural/mural"
)

var _ mural.Armazem = (*mural.Arquivo)(nil)

func TestCorretorValidar(t *testing.T) {
	r, err := mural.Validar("  Ana ", " oi\nmundo ")
	if err != nil || r.Autor != "Ana" || r.Texto != "oi\nmundo" {
		t.Errorf("Validar devolveu %+v e %v", r, err)
	}
	if _, err := mural.Validar(strings.Repeat("é", 30), strings.Repeat("é", 300)); err != nil {
		t.Errorf("no limite de caracteres, o erro foi %v", err)
	}
	for _, c := range []struct{ autor, texto, partes string }{
		{" ", "x", "campo obrigatorio"}, {"a", "", "campo obrigatorio"}, {strings.Repeat("a", 31), "x", "maximo de 30 caracteres"}, {"a", strings.Repeat("a", 301), "maximo de 300 caracteres"},
	} {
		_, err := mural.Validar(c.autor, c.texto)
		var e *mural.ErroCampo
		if !errors.As(err, &e) || !strings.Contains(err.Error(), c.partes) {
			t.Errorf("Validar com %d e %d letras devolveu %v; o certo e um *ErroCampo com %q", len(c.autor), len(c.texto), err, c.partes)
		}
	}
	if _, err := mural.Validar("", ""); err == nil || strings.Count(err.Error(), "campo obrigatorio") != 2 {
		t.Errorf("com os dois vazios, o erro foi %v; o certo e ter os dois", err)
	}
}

func ids(r []mural.Recado) string {
	var s []int
	for _, x := range r {
		s = append(s, x.ID)
	}
	return fmt.Sprint(s)
}

func TestCorretorArquivo(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "m.json")
	a, err := mural.Abrir(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 7 {
		r, err := a.Incluir(mural.Recado{Autor: "Ana", Texto: fmt.Sprint("Texto ", i%2)})
		if err != nil || r.ID != i+1 {
			t.Fatalf("Incluir devolveu %+v e %v; o ID certo e %d", r, err, i+1)
		}
	}
	for _, c := range []struct {
		busca           string
		pagina, tamanho int
		certo           string
		total           int
	}{{"", 1, 3, "[7 6 5]", 7}, {"", 3, 3, "[1]", 7}, {"", 4, 3, "[]", 7}, {"TEXTO 1", 1, 5, "[6 4 2]", 3}, {"ana", 2, 5, "[2 1]", 7}, {"zz", 1, 5, "[]", 0}} {
		r, total, err := a.Listar(c.busca, c.pagina, c.tamanho)
		if ids(r) != c.certo || total != c.total || err != nil {
			t.Errorf("Listar(%q, %d, %d) devolveu %s, %d e %v; o certo e %s e %d", c.busca, c.pagina, c.tamanho, ids(r), total, err, c.certo, c.total)
		}
	}
	if err := a.Apagar(7); err != nil {
		t.Errorf("Apagar(7) devolveu %v", err)
	}
	if err := a.Apagar(7); !errors.Is(err, mural.ErrNaoExiste) {
		t.Errorf("Apagar de novo devolveu %v", err)
	}
	if a, err = mural.Abrir(arquivo); err != nil {
		t.Fatal(err)
	}
	if r, _ := a.Incluir(mural.Recado{Autor: "x", Texto: "y"}); r.ID != 8 {
		t.Errorf("depois de apagar o 7 e reabrir, o novo ID foi %d; o certo e 8", r.ID)
	}
	var wg sync.WaitGroup
	for range 30 {
		wg.Go(func() { a.Incluir(mural.Recado{Autor: "z", Texto: "z"}); a.Listar("z", 1, 5) })
	}
	wg.Wait()
	if _, total, _ := a.Listar("z", 1, 5); total != 30 {
		t.Errorf("de 30 recados juntos, ficaram %d", total)
	}
	os.WriteFile(arquivo, []byte("{"), 0o600)
	if _, err := mural.Abrir(arquivo); err == nil {
		t.Error("um arquivo corrompido foi aceito")
	}
}
