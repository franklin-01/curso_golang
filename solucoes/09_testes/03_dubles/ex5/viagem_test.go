package viagem_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"viagem"
)

var (
	errLotado = errors.New("lotado")
	errRede   = errors.New("sem rede")
)

type diario struct{ linhas []string }

func (d *diario) anotar(formato string, valores ...any) {
	d.linhas = append(d.linhas, fmt.Sprintf(formato, valores...))
}

type reservador struct {
	nome         string
	d            *diario
	erro         error
	erroCancelar error
}

func (r *reservador) Reservar(cliente string) (string, error) {
	r.d.anotar("reservar %s para %s", r.nome, cliente)
	return "cod-" + r.nome, r.erro
}

func (r *reservador) Cancelar(codigo string) error {
	r.d.anotar("cancelar %s", codigo)
	return r.erroCancelar
}

type cobrador struct {
	d    *diario
	erro error
}

func (c *cobrador) Cobrar(cliente string, valor int) error {
	c.d.anotar("cobrar %d de %s", valor, cliente)
	return c.erro
}

type cena struct {
	d          *diario
	voo, hotel *reservador
	cobrador   *cobrador
}

func nova() *cena {
	d := &diario{}
	return &cena{d, &reservador{nome: "voo", d: d}, &reservador{nome: "hotel", d: d}, &cobrador{d: d}}
}

func (c *cena) comprar() (viagem.Compra, error) {
	return viagem.Nova(c.voo, c.hotel, c.cobrador).Comprar("Ana", 900)
}

func (c *cena) confere(t *testing.T, esperado ...string) {
	t.Helper()
	if !slices.Equal(c.d.linhas, esperado) {
		t.Errorf("aconteceu %q; esperado %q", c.d.linhas, esperado)
	}
}

func TestTudoCerto(t *testing.T) {
	c := nova()
	r, err := c.comprar()
	if err != nil || r != (viagem.Compra{Voo: "cod-voo", Hotel: "cod-hotel"}) {
		t.Errorf("Comprar = %+v, %v", r, err)
	}
	c.confere(t, "reservar voo para Ana", "reservar hotel para Ana", "cobrar 900 de Ana")
}

func TestVooFalha(t *testing.T) {
	c := nova()
	c.voo.erro = errLotado
	if _, err := c.comprar(); !errors.Is(err, errLotado) {
		t.Errorf("o erro foi %v; esperado %v", err, errLotado)
	}
	c.confere(t, "reservar voo para Ana")
}

func TestHotelFalha(t *testing.T) {
	c := nova()
	c.hotel.erro = errLotado
	if _, err := c.comprar(); !errors.Is(err, errLotado) {
		t.Errorf("o erro foi %v; esperado %v", err, errLotado)
	}
	c.confere(t, "reservar voo para Ana", "reservar hotel para Ana", "cancelar cod-voo")
}

func TestCobrancaFalha(t *testing.T) {
	c := nova()
	c.cobrador.erro = errRede
	if r, err := c.comprar(); !errors.Is(err, errRede) || r != (viagem.Compra{}) {
		t.Errorf("Comprar = %+v, %v; esperado a compra vazia e %v", r, err, errRede)
	}
	c.confere(t, "reservar voo para Ana", "reservar hotel para Ana", "cobrar 900 de Ana",
		"cancelar cod-hotel", "cancelar cod-voo")
}

func TestCancelamentoFalha(t *testing.T) {
	c := nova()
	c.cobrador.erro = errLotado
	c.hotel.erroCancelar = errRede
	_, err := c.comprar()
	if !errors.Is(err, errLotado) || !errors.Is(err, errRede) {
		t.Errorf("o erro foi %v; esperado as duas causas", err)
	}
	if len(c.d.linhas) != 5 {
		t.Errorf("o voo tambem deveria ser cancelado: %q", c.d.linhas)
	}
}
