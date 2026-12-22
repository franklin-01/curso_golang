package tabela_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"tabela"
)

type Venda struct {
	Produto string `csv:"produto"`
	Quant   int    `csv:"quantidade"`
	Preco   float64
	Pago    bool      `csv:"pago"`
	Quando  time.Time `csv:"quando"`
	Nota    *string   `csv:"nota"`
	Grande  *int64    `csv:"grande"`
	Interno string    `csv:"-"`
	oculto  int
}

func ler[T any](s string) (lista []T, erro error) {
	for v, err := range tabela.Ler[T](strings.NewReader(s)) {
		if erro != nil {
			return nil, errors.New("a sequencia continuou depois do erro")
		}
		if erro = err; err == nil {
			lista = append(lista, v)
		}
	}
	return lista, erro
}

func TestCorretor(t *testing.T) {
	nota, grande := "a \"b\", c\nd", int64(1)<<60
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	vendas := []Venda{{Produto: "pão, x", Quant: -3, Preco: 0.1, Pago: true, Quando: hora, Nota: &nota, Grande: &grande}, {Preco: 1e21}}
	var b strings.Builder
	if err := tabela.Escrever(&b, vendas); err != nil {
		t.Fatal(err)
	}
	certo := "produto,quantidade,Preco,pago,quando,nota,grande\n\"pão, x\",-3,0.1,true,2026-03-10T12:00:00Z,\"a \"\"b\"\", c\nd\",1152921504606846976\n,0,1e+21,false,0001-01-01T00:00:00Z,,\n"
	if b.String() != certo {
		t.Errorf("Escrever deu\n%s\no certo e\n%s", b.String(), certo)
	}
	if lista, err := ler[Venda](certo); err != nil || !reflect.DeepEqual(lista, vendas) {
		t.Errorf("a ida e volta deu %+v e %v", lista, err)
	}
	b.Reset()
	if err := tabela.Escrever(&b, []Venda{}); err != nil || strings.Count(b.String(), "\n") != 1 {
		t.Errorf("sem itens, Escrever deu %q e %v; o certo e so o cabecalho", b.String(), err)
	}

	type par struct {
		A int `csv:"a"`
		B string
	}
	if l, err := ler[par]("B,a\nx,1\ny,2\n"); err != nil || !reflect.DeepEqual(l, []par{{1, "x"}, {2, "y"}}) {
		t.Errorf("com as colunas trocadas, Ler deu %+v e %v", l, err)
	}
	for texto, partes := range map[string][]string{
		"a,B\n1,x\n\nz,y\n": {"linha 4", "a"}, "a\n1\n": {"B"}, "a,B,C\n1,2,3\n": {"C"}, "a,B,a\n1,2,3\n": {"a"}, "": {""}, "a,B\n1\n": {""}, "a,B\n,x\n": {"linha 2", "a"},
	} {
		_, err := ler[par](texto)
		if err == nil {
			t.Errorf("Ler(%q) nao deu erro", texto)
			continue
		}
		for _, p := range partes {
			if !strings.Contains(err.Error(), p) {
				t.Errorf("Ler(%q) deu o erro %q, sem %q", texto, err, p)
			}
		}
	}
	for v, err := range tabela.Ler[par](strings.NewReader("a,B\n1,x\nruim,y\n")) {
		if err != nil || v.A != 1 {
			t.Errorf("a primeira linha deu %+v e %v", v, err)
		}
		break
	}
	type ruim struct{ M []int }
	b.Reset()
	if err := tabela.Escrever(&b, []ruim{}); err == nil || b.Len() > 0 {
		t.Errorf("com um tipo sem suporte, Escrever deu %v, e escreveu %q", err, b.String())
	}
	if _, err := ler[ruim]("M\n1\n"); err == nil {
		t.Errorf("com um tipo sem suporte, Ler nao deu erro")
	}
	if err := tabela.Escrever(&b, []int{1}); err == nil {
		t.Errorf("Escrever aceitou []int")
	}
	if err := tabela.Escrever(iotest.TruncateWriter(falha{}, 0), vendas); err != nil {
		t.Errorf("Escrever deu %v", err)
	}
	if err := tabela.Escrever(falha{}, vendas); err == nil {
		t.Errorf("Escrever ignorou um erro de gravacao")
	}
}

type falha struct{}

func (falha) Write([]byte) (int, error) { return 0, errors.New("disco cheio") }
