package mapear

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type Livro struct {
	Titulo string `mapa:"titulo"`
	Preco  int    `mapa:"preco" json:"valor"`
	Lido   bool
	Senha  string `mapa:"-"`
	Prazo  time.Duration
	notas  string
}

func TestParaMap(t *testing.T) {
	l := Livro{"Go", 50, true, "x", time.Second, "n"}
	certo := "map[Lido:true Prazo:1s preco:50 titulo:Go]"
	for _, v := range []any{l, &l} {
		if m, err := ParaMap(v); fmt.Sprint(m) != certo || err != nil {
			t.Errorf("ParaMap(%T) deu %v e %v; o certo e %s", v, m, err, certo)
		}
	}
	for _, v := range []any{nil, 5, "x", (*Livro)(nil), []Livro{l}, new(int)} {
		if m, err := ParaMap(v); err == nil {
			t.Errorf("ParaMap(%T) deu %v, sem erro", v, m)
		}
	}
}

func TestDeMap(t *testing.T) {
	inicial := Livro{Titulo: "antes", Senha: "s", notas: "n"}
	l := inicial
	if err := DeMap(map[string]any{"preco": 7, "Lido": true, "Prazo": time.Minute}, &l); err != nil || l != (Livro{"antes", 7, true, "s", time.Minute, "n"}) {
		t.Errorf("DeMap deu %+v e %v", l, err)
	}
	for chave, valor := range map[string]any{"preco": "7", "Prazo": int64(5), "Preco": 7, "Senha": "x", "-": "x", "notas": "x", "Lido": nil} {
		l = inicial
		err := DeMap(map[string]any{"titulo": "novo", chave: valor}, &l)
		if err == nil || !strings.Contains(err.Error(), chave) {
			t.Errorf("DeMap com %s = %#v deu o erro %v; ele precisa dizer a chave", chave, valor, err)
		}
		if l != inicial {
			t.Errorf("DeMap falhou com %s, mas mudou o destino para %+v", chave, l)
		}
	}
	for _, d := range []any{nil, l, 5, (*Livro)(nil), new(int)} {
		if err := DeMap(map[string]any{}, d); err == nil {
			t.Errorf("DeMap aceitou o destino %T", d)
		}
	}
}
