package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestCompras(t *testing.T) {
	h := rotas()
	confere(t, "lista vazia", pedir(h, "GET", "/", ""), 200, "<p>Lista vazia.</p>", `name="nome"`)
	for _, item := range []string{"pao", "leite", "cafe"} {
		w := pedir(h, "POST", "/itens", "nome="+item)
		confere(t, "POST /itens "+item, w, 303)
		if l := w.Header().Get("Location"); l != "/" {
			t.Errorf("o Location e %q; o certo e /", l)
		}
	}
	corpo := pedir(h, "GET", "/", "").Body.String()
	if p, l, c := strings.Index(corpo, "<li>pao"), strings.Index(corpo, "<li>leite"), strings.Index(corpo, "<li>cafe"); p < 0 || l < p || c < l {
		t.Errorf("os itens estao faltando, ou fora de ordem:\n%s", corpo)
	}
	confere(t, "o formulario de cada item", pedir(h, "GET", "/", ""), 200, `action="/itens/2/apagar"`, `action="/itens/2/feito"`)
	if strings.Contains(corpo, "Lista vazia") {
		t.Errorf("a lista nao esta vazia")
	}
	confere(t, "item vazio", pedir(h, "POST", "/itens", "nome=+"), 422, "informe o nome", "<li>pao")
	confere(t, "item repetido", pedir(h, "POST", "/itens", "nome=+PAO"), 422, "item repetido", `value="PAO"`)
	feito := regexp.MustCompile(`<li class="feito">\s*leite`)
	confere(t, "marcar", pedir(h, "POST", "/itens/2/feito", ""), 303)
	if !feito.MatchString(pedir(h, "GET", "/", "").Body.String()) {
		t.Errorf("o leite deveria ter a classe feito")
	}
	confere(t, "desmarcar", pedir(h, "POST", "/itens/2/feito", ""), 303)
	confere(t, "depois de desmarcar", pedir(h, "GET", "/", ""), 200, "<li>leite")
	confere(t, "apagar", pedir(h, "POST", "/itens/3/apagar", ""), 303)
	if strings.Contains(pedir(h, "GET", "/", "").Body.String(), "cafe") {
		t.Errorf("o cafe nao foi apagado")
	}
	pedir(h, "POST", "/itens", "nome=suco")
	confere(t, "o id nao se repete", pedir(h, "GET", "/", ""), 200, "/itens/4/apagar")
	for _, url := range []string{"/itens/3/apagar", "/itens/99/feito", "/itens/x/feito"} {
		confere(t, "POST "+url, pedir(h, "POST", url, ""), 404)
	}
	confere(t, "GET para apagar", pedir(h, "GET", "/itens/1/apagar", ""), 405)
	confere(t, "cada chamada cria uma lista", pedir(rotas(), "GET", "/", ""), 200, "Lista vazia")
}
