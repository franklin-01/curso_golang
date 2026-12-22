package main

import "testing"

func TestAgenda(t *testing.T) {
	a := NovaAgenda()
	if r := a.Adicionar(Contato{Nome: "Rui", Telefone: "1", Email: "r@x"}); r != "" {
		t.Fatalf("Adicionar um contato valido devolveu %q; o certo e \"\"", r)
	}
	a.Adicionar(Contato{Nome: "Ana", Telefone: "2", Email: "bruna@x"})
	for _, c := range []struct {
		contato Contato
		certo   string
	}{
		{Contato{Nome: "", Email: "a@b"}, "nome vazio"},
		{Contato{Nome: "Leo", Email: "ab"}, "email invalido"},
		{Contato{Nome: "Rui", Email: "a@b"}, "contato ja existe"},
	} {
		if r := a.Adicionar(c.contato); r != c.certo {
			t.Errorf("Adicionar(%+v) devolveu %q; o certo e %q", c.contato, r, c.certo)
		}
	}
	if l := a.Listar(); len(l) != 2 || l[0].Nome != "Ana" || l[1].Nome != "Rui" {
		t.Errorf("Listar devolveu %+v; o certo e Ana e Rui, nesta ordem", l)
	}
	if l := a.Buscar("RU"); len(l) != 2 {
		t.Errorf("Buscar(\"RU\") devolveu %+v; o certo sao os dois (Rui e bruna@x)", l)
	}
	if l := a.Buscar("zz"); len(l) != 0 {
		t.Errorf("Buscar(\"zz\") devolveu %+v; o certo e vazio", l)
	}
	if !a.Remover("Rui") || a.Remover("Rui") || len(a.Listar()) != 1 {
		t.Errorf("Remover deve devolver true na primeira vez e false na segunda")
	}
}
