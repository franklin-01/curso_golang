package main

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestInscricao(t *testing.T) {
	h := rotas(func() time.Time { return time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC) })
	campos := func(muda ...string) string {
		v := url.Values{"nome": {"Rui"}, "email": {"rui@x.com"}, "nascimento": {"1996-03-10"}, "tema": {"go", "web"}}
		for i := 0; i < len(muda); i += 2 {
			if muda[i+1] == "" {
				v.Del(muda[i])
				continue
			}
			v[muda[i]] = strings.Split(muda[i+1], "|")
		}
		return v.Encode()
	}
	confere(t, "GET /inscricao", pedir(h, "GET", "/inscricao", ""), 200, "<form", `name="nome"`, `name="email"`, `name="nascimento"`, `value="banco"`)
	w := pedir(h, "POST", "/inscricao", campos())
	confere(t, "inscricao certa", w, 303)
	if l := w.Header().Get("Location"); l != "/inscritos" {
		t.Errorf("o Location e %q; o certo e /inscritos", l)
	}
	confere(t, "16 anos hoje", pedir(h, "POST", "/inscricao", campos("nome", "Ana", "email", "ana@x.com", "nascimento", "2010-03-10", "tema", "banco")), 303)
	confere(t, "amanha faz 30", pedir(h, "POST", "/inscricao", campos("nome", "Bia", "email", "bia@x.com", "nascimento", "1996-03-11")), 303)
	w = pedir(h, "GET", "/inscritos", "")
	confere(t, "GET /inscritos", w, 200, "<li>Ana (16 anos): banco</li>", "<li>Bia (29 anos): go, web</li>", "<li>Rui (30 anos): go, web</li>")
	if c := w.Body.String(); strings.Index(c, "Ana") > strings.Index(c, "Rui") {
		t.Errorf("os inscritos devem estar em ordem alfabetica")
	}
	for _, c := range []struct{ campo, valor, erro string }{
		{"nome", "", "informe o nome"}, {"nome", strings.Repeat("é", 41), "nome longo demais"},
		{"email", "", "email invalido"}, {"email", "a.com", "email invalido"}, {"email", "Rui <a@b.com>", "email invalido"}, {"email", "RUI@x.com", "email ja inscrito"},
		{"nascimento", "", "data invalida"}, {"nascimento", "10/03/1996", "data invalida"}, {"nascimento", "2026-03-11", "data invalida"}, {"nascimento", "2010-03-11", "menor de 16 anos"},
		{"tema", "", "escolha um tema"}, {"tema", "go|cobol", "tema invalido"},
	} {
		outro := campos("email", "novo@x.com", c.campo, c.valor)
		w := pedir(h, "POST", "/inscricao", outro)
		confere(t, c.campo+"="+c.valor, w, 422, `<p class="erro">`+c.erro+"</p>")
		if n := strings.Count(w.Body.String(), `class="erro"`); n != 1 {
			t.Errorf("%s=%s: ha %d erros na pagina; o certo e 1", c.campo, c.valor, n)
		}
	}
	confere(t, "nome de 40 caracteres", pedir(h, "POST", "/inscricao", campos("nome", strings.Repeat("é", 40), "email", "q@x.com")), 303)
	w = pedir(h, "POST", "/inscricao", campos("nome", "", "email", "zz", "nascimento", "ontem"))
	confere(t, "tres erros", w, 422, "informe o nome", "email invalido", "data invalida", `value="zz"`, `value="ontem"`, `value="go" checked>`, `value="web" checked>`, `value="banco">`)
}
