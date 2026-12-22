package main

import (
	"errors"
	"testing"
)

func TestProteger(t *testing.T) {
	if err := proteger(func() error { return nil }); err != nil {
		t.Errorf("proteger de uma funcao que da certo devolveu %v", err)
	}
	outro := errors.New("x")
	if err := proteger(func() error { return outro }); err != outro {
		t.Errorf("proteger deve devolver o erro da funcao; devolveu %v", err)
	}
	err := proteger(func() error { panic("bum") })
	var p *ErroPanico
	if !errors.As(err, &p) || p.Valor != "bum" || err.Error() != "panico: bum" {
		t.Errorf("com panic(\"bum\"), proteger devolveu %v", err)
	}
}

func TestTentar(t *testing.T) {
	n := 0
	contar := func(certoNa int, erro error) func() error {
		n = 0
		return func() error {
			n++
			if n >= certoNa {
				return nil
			}
			return erro
		}
	}
	if err := tentar(3, contar(3, ErrTemporario)); err != nil || n != 3 {
		t.Errorf("certo na 3a tentativa: %d chamadas e erro %v", n, err)
	}
	err := tentar(3, contar(9, ErrTemporario))
	if n != 3 || !errors.Is(err, ErrTemporario) || err.Error() != "desisti apos 3 tentativas: falha temporaria" {
		t.Errorf("sempre temporario: %d chamadas e erro %v", n, err)
	}
	outro := errors.New("fatal")
	if err := tentar(3, contar(9, outro)); n != 1 || !errors.Is(err, outro) {
		t.Errorf("um erro que nao e temporario nao deve ser repetido: %d chamadas e erro %v", n, err)
	}
	if err := tentar(3, contar(2, errors.Join(outro, ErrTemporario))); n != 2 || err != nil {
		t.Errorf("ErrTemporario embrulhado tambem e temporario: %d chamadas e erro %v", n, err)
	}
}
