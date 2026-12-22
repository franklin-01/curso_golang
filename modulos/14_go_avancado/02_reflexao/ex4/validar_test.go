package validar

import (
	"errors"
	"strings"
	"testing"
)

type Endereco struct {
	Rua string `json:"rua,omitempty" validar:"obrigatorio"`
}

type Item struct {
	Nome  string `json:"nome" validar:"obrigatorio,max=10"`
	Quant int    `json:"quant" validar:"min=1,max=99"`
}

type Pedido struct {
	Cliente  string    `json:"cliente" validar:"min=3"`
	Tipo     string    `json:"tipo" validar:"um=casa|loja"`
	Itens    []Item    `json:"itens" validar:"min=1"`
	Endereco Endereco  `json:"endereco"`
	Cobranca *Endereco `json:"cobranca"`
	Codigo   string
	Aceito   bool `validar:"obrigatorio"`
	interno  string
}

func certo() Pedido {
	return Pedido{Cliente: "Ana", Tipo: "loja", Itens: []Item{{"pao", 1}, {"café com pã", 99}}[:1], Endereco: Endereco{"R"}, Aceito: true}
}

func TestDados(t *testing.T) {
	for _, c := range []struct {
		nome  string
		mudar func(*Pedido)
		texto string
	}{
		{"certo", func(p *Pedido) {}, ""},
		{"cliente", func(p *Pedido) { p.Cliente = "éé" }, "cliente: minimo de 3"},
		{"tipo", func(p *Pedido) { p.Tipo = "casa|loja" }, "tipo: deve ser um destes: casa, loja"},
		{"sem itens", func(p *Pedido) { p.Itens = nil }, "itens: minimo de 1"},
		{"itens", func(p *Pedido) { p.Itens = []Item{{"pao", 1}, {"", 100}, {"café com pão", 0}} }, "itens[1].nome: obrigatorio\nitens[1].quant: maximo de 99\nitens[2].nome: maximo de 10\nitens[2].quant: minimo de 1"},
		{"dez runes", func(p *Pedido) { p.Itens[0].Nome = "ãããããããããã" }, ""},
		{"struct", func(p *Pedido) { p.Endereco.Rua = "" }, "endereco.rua: obrigatorio"},
		{"ponteiro", func(p *Pedido) { p.Cobranca = &Endereco{} }, "cobranca.rua: obrigatorio"},
		{"sem json", func(p *Pedido) { p.Aceito = false }, "Aceito: obrigatorio"},
	} {
		p := certo()
		c.mudar(&p)
		for _, v := range []any{p, &p} {
			err := Validar(v)
			if c.texto == "" {
				if err != nil {
					t.Errorf("%s: Validar devolveu %v", c.nome, err)
				}
				continue
			}
			var e Erros
			if !errors.As(err, &e) || err.Error() != c.texto || len(e) != strings.Count(c.texto, "\n")+1 {
				t.Errorf("%s: Validar devolveu\n%v\no certo e\n%s", c.nome, err, c.texto)
			}
		}
	}
}

func TestPonteiros(t *testing.T) {
	type a struct {
		E *Endereco `validar:"obrigatorio"`
	}
	if err := Validar(a{}); err == nil || err.Error() != "E: obrigatorio" {
		t.Errorf("com um ponteiro nil obrigatorio, Validar devolveu %v", err)
	}
	type b struct {
		L []*Item
	}
	if err := Validar(b{L: []*Item{nil, {"x", 0}}}); err == nil || err.Error() != "L[1].quant: minimo de 1" {
		t.Errorf("com um slice de ponteiros, Validar devolveu %v", err)
	}
}

func TestErrosDoPrograma(t *testing.T) {
	for nome, v := range map[string]any{
		"nil": nil, "int": 5, "ponteiro nil": (*Pedido)(nil), "slice": []Item{},
		"regra desconhecida": struct {
			A string `validar:"bonito"`
		}{"x"},
		"numero errado": struct {
			A string `validar:"min=x"`
		}{"x"},
		"min de bool": struct {
			A bool `validar:"min=1"`
		}{true},
		"um de int": struct {
			A int `validar:"um=1|2"`
		}{1},
	} {
		err := Validar(v)
		var e Erros
		if err == nil || errors.As(err, &e) {
			t.Errorf("%s: Validar devolveu %v; o certo e um erro que nao seja Erros", nome, err)
		}
	}
}
