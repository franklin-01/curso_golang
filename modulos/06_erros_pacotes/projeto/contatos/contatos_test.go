package contatos_test

import (
	"errors"
	"reflect"
	"testing"

	"exemplo.com/agenda/contatos"
)

func TestAgenda(t *testing.T) {
	tipo := reflect.TypeOf(contatos.Agenda{})
	for i := 0; i < tipo.NumField(); i++ {
		if tipo.Field(i).IsExported() {
			t.Errorf("o campo %s da Agenda e publico", tipo.Field(i).Name)
		}
	}
	a := contatos.Nova()
	rui := contatos.Contato{Nome: "Rui", Telefone: "1", Email: "r@x"}
	if err := a.Adicionar(rui); err != nil {
		t.Fatalf("Adicionar um contato valido devolveu %v", err)
	}
	a.Adicionar(contatos.Contato{Nome: "Ana", Telefone: "2", Email: "bruna@x"})
	for nome, c := range map[string]struct {
		err   error
		certo error
	}{
		"nome vazio":              {a.Adicionar(contatos.Contato{Email: "a@b"}), contatos.ErrNomeVazio},
		"email sem @":             {a.Adicionar(contatos.Contato{Nome: "L", Email: "ab"}), contatos.ErrEmailInvalido},
		"contato repetido":        {a.Adicionar(rui), contatos.ErrJaExiste},
		"remover quem nao existe": {a.Remover("Z"), contatos.ErrNaoEncontrado},
		"telefone de ninguem":     {a.MudarTelefone("Z", "1"), contatos.ErrNaoEncontrado},
	} {
		if !errors.Is(c.err, c.certo) {
			t.Errorf("%s: o erro foi %v; o certo e %v", nome, c.err, c.certo)
		}
	}
	if err := a.MudarTelefone("Rui", "9"); err != nil {
		t.Errorf("MudarTelefone devolveu %v", err)
	}
	l := a.Listar()
	if len(l) != 2 || l[0].Nome != "Ana" || l[1].Telefone != "9" {
		t.Errorf("Listar devolveu %+v", l)
	}
	if l := a.Buscar("RU"); len(l) != 2 {
		t.Errorf("Buscar(\"RU\") devolveu %+v", l)
	}
	if err := a.Remover("Rui"); err != nil || len(a.Listar()) != 1 {
		t.Errorf("Remover devolveu %v", err)
	}
}
