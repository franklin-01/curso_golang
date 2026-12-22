package viagem_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"viagem"
)

type servico struct {
	nome             string
	diario           *[]string
	erro, erroDesfaz error
}

func (s servico) anotar(texto string) { *s.diario = append(*s.diario, texto) }

func (s servico) Reservar(c string) (string, error) {
	s.anotar("reservar " + s.nome + " " + c)
	if s.erro != nil {
		return "", s.erro
	}
	return s.nome + "1", nil
}

func (s servico) Cancelar(codigo string) error {
	s.anotar("cancelar " + codigo)
	return s.erroDesfaz
}

func (s servico) Cobrar(c string, v int) error {
	s.anotar(fmt.Sprint("cobrar ", c, " ", v))
	return s.erro
}

func TestCorretor(t *testing.T) {
	a, b, c := errors.New("a"), errors.New("b"), errors.New("c")
	for _, k := range []struct {
		nome                                         string
		voo, hotel, cobranca, desfazVoo, desfazHotel error
		diario, prefixo                              string
	}{
		{"tudo certo", nil, nil, nil, nil, nil, "reservar V ana,reservar H ana,cobrar ana 9", ""},
		{"voo", a, nil, nil, nil, nil, "reservar V ana", "voo: a"},
		{"hotel", nil, a, nil, nil, nil, "reservar V ana,reservar H ana,cancelar V1", "hotel: a"},
		{"cobranca", nil, nil, a, nil, nil, "reservar V ana,reservar H ana,cobrar ana 9,cancelar H1,cancelar V1", "cobranca: a"},
		{"cancelamentos", nil, nil, a, b, c, "reservar V ana,reservar H ana,cobrar ana 9,cancelar H1,cancelar V1", "cobranca: a"},
		{"cancelamento do voo", nil, a, nil, b, nil, "reservar V ana,reservar H ana,cancelar V1", "hotel: a"},
	} {
		var diario []string
		ag := viagem.Nova(servico{"V", &diario, k.voo, k.desfazVoo}, servico{"H", &diario, k.hotel, k.desfazHotel}, servico{"C", &diario, k.cobranca, nil})
		compra, err := ag.Comprar("ana", 9)
		if d := strings.Join(diario, ","); d != k.diario {
			t.Errorf("%s: aconteceu %q; o certo e %q", k.nome, d, k.diario)
		}
		if k.prefixo == "" {
			if err != nil || compra != (viagem.Compra{Voo: "V1", Hotel: "H1"}) {
				t.Errorf("%s: Comprar devolveu %+v e %v", k.nome, compra, err)
			}
			continue
		}
		if err == nil || !strings.HasPrefix(err.Error(), k.prefixo) || compra != (viagem.Compra{}) {
			t.Errorf("%s: Comprar devolveu %+v e o erro %v; o erro deve comecar com %q", k.nome, compra, err, k.prefixo)
		}
		for _, causa := range []error{k.voo, k.hotel, k.cobranca, k.desfazVoo, k.desfazHotel} {
			if causa != nil && !errors.Is(err, causa) {
				t.Errorf("%s: o erro %v perdeu a causa %v", k.nome, err, causa)
			}
		}
	}
}
