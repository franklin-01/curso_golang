package armazem_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"exemplo.com/recados/armazem"
)

func TestRegras(t *testing.T) {
	for _, tipo := range []string{"memoria", "json", "texto"} {
		arquivo := filepath.Join(t.TempDir(), "dados")
		a, err := armazem.Abrir(tipo, arquivo)
		if err != nil {
			t.Errorf("%s: Abrir devolveu %v", tipo, err)
			continue
		}
		estranho := "x = \"1\"\\\n\tação"
		a.Guardar("b", "2")
		a.Guardar("a=\" \n", estranho)
		a.Guardar("b", "novo")
		if err := a.Guardar("", "x"); err == nil || err.Error() != "chave vazia" {
			t.Errorf("%s: Guardar com chave vazia devolveu %v", tipo, err)
		}
		_, err = a.Pegar("z")
		if !errors.Is(err, armazem.ErrNaoExiste) || err.Error() != "z: chave nao existe" {
			t.Errorf("%s: Pegar(z) devolveu o erro %v", tipo, err)
		}
		if err := a.Apagar("z"); !errors.Is(err, armazem.ErrNaoExiste) {
			t.Errorf("%s: Apagar(z) devolveu %v", tipo, err)
		}
		if tipo != "memoria" {
			if a, err = armazem.Abrir(tipo, arquivo); err != nil {
				t.Errorf("%s: reabrir devolveu %v", tipo, err)
				continue
			}
		}
		if v, err := a.Pegar("a=\" \n"); v != estranho || err != nil {
			t.Errorf("%s: um texto com aspas e quebras voltou como %q e %v", tipo, v, err)
		}
		if v, _ := a.Pegar("b"); v != "novo" {
			t.Errorf("%s: b vale %q; o certo e \"novo\"", tipo, v)
		}
		if c, err := a.Chaves(); fmt.Sprintf("%q", c) != `["a=\" \n" "b"]` || err != nil {
			t.Errorf("%s: Chaves devolveu %q e %v", tipo, c, err)
		}
		if err := a.Apagar("b"); err != nil {
			t.Errorf("%s: Apagar(b) devolveu %v", tipo, err)
		}
		if c, _ := a.Chaves(); len(c) != 1 {
			t.Errorf("%s: depois de Apagar, restaram %q", tipo, c)
		}
	}
	if _, err := armazem.Abrir("xml", "x"); !errors.Is(err, armazem.ErrTipo) {
		t.Errorf("Abrir(xml) devolveu %v", err)
	}
}

func TestCorrompido(t *testing.T) {
	for tipo, ruim := range map[string]string{"json": "{", "texto": "\"a\"=\"b\nlixo\n"} {
		arquivo := filepath.Join(t.TempDir(), "dados")
		os.WriteFile(arquivo, []byte(ruim), 0o644)
		if _, err := armazem.Abrir(tipo, arquivo); err == nil {
			t.Errorf("%s: um arquivo corrompido foi aceito", tipo)
		}
	}
}

func TestRegistro(t *testing.T) {
	m, err := armazem.Abrir("memoria", "")
	if err != nil {
		t.Fatal(err)
	}
	var s strings.Builder
	a := armazem.ComRegistro(m, &s)
	a.Guardar("k", "v")
	v, _ := a.Pegar("k")
	a.Pegar("z")
	a.Chaves()
	a.Apagar("k")
	if v != "v" {
		t.Errorf("com o registro, Pegar devolveu %q", v)
	}
	if s.String() != "guardar k: ok\npegar k: ok\npegar z: z: chave nao existe\nlistar: ok\napagar k: ok\n" {
		t.Errorf("o registro ficou assim:\n%s", s.String())
	}
}
