package cofre_test

import (
	"errors"
	"reflect"
	"testing"

	"banco/cofre"
)

func TestCofre(t *testing.T) {
	tipo := reflect.TypeOf(cofre.Cofre{})
	for i := 0; i < tipo.NumField(); i++ {
		if tipo.Field(i).IsExported() {
			t.Errorf("o campo %s ainda e publico", tipo.Field(i).Name)
		}
	}
	c := cofre.Novo("abc")
	if err := c.Guardar("x"); !errors.Is(err, cofre.ErrFechado) {
		t.Errorf("Guardar com o cofre fechado devolveu %v", err)
	}
	if err := c.Abrir("errada"); !errors.Is(err, cofre.ErrSenha) {
		t.Errorf("Abrir com a senha errada devolveu %v", err)
	}
	if err := c.Guardar("x"); !errors.Is(err, cofre.ErrFechado) {
		t.Errorf("a senha errada nao pode abrir o cofre")
	}
	if err := c.Abrir("abc"); err != nil {
		t.Errorf("Abrir com a senha certa devolveu %v", err)
	}
	if err := c.Guardar("x"); err != nil || c.Quantidade() != 1 {
		t.Errorf("depois de guardar: erro %v e quantidade %d", err, c.Quantidade())
	}
	c.Fechar()
	if err := c.Guardar("y"); !errors.Is(err, cofre.ErrFechado) || c.Quantidade() != 1 {
		t.Errorf("depois de Fechar, Guardar devolveu %v", err)
	}
}
