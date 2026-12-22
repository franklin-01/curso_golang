package loja

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLoja(t *testing.T) {
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	h := Nova([]Produto{{7, "cafe", 1590}, {3, "pao <doce>", 5}}, func() time.Time { return hora })
	w := pedir(h, "GET", "/", "")
	confere(t, "GET /", w, 200, "cafe", "R$ 15,90", "pao &lt;doce&gt;", "R$ 0,05", "Carrinho: 0 itens")
	if len(w.Result().Cookies()) != 0 {
		t.Errorf("quem so olhou ganhou um cookie")
	}
	confere(t, "GET /carrinho", pedir(h, "GET", "/carrinho", ""), 200, "Carrinho vazio")
	for _, corpo := range []string{"produto=99&quantidade=1", "produto=x&quantidade=1", "produto=7&quantidade=0", "produto=7&quantidade=100", "produto=7"} {
		w := pedir(h, "POST", "/carrinho", corpo)
		confere(t, "POST /carrinho com "+corpo, w, 422)
		if len(w.Result().Cookies()) != 0 {
			t.Errorf("um POST com erro criou uma sessao")
		}
	}
	novo := func(corpo string) string {
		t.Helper()
		w := pedir(h, "POST", "/carrinho", corpo)
		confere(t, "POST /carrinho", w, 303)
		if l := w.Header().Get("Location"); l != "/carrinho" || len(w.Result().Cookies()) != 1 {
			t.Fatalf("o primeiro POST redirecionou para %q, com os cookies %v", l, w.Result().Cookies())
		}
		return "Cookie: sessao=" + w.Result().Cookies()[0].Value
	}
	ana := novo("produto=3&quantidade=10")
	rui := novo("produto=7&quantidade=1")
	confere(t, "mais um produto", pedir(h, "POST", "/carrinho", "produto=7&quantidade=2", ana), 303)
	confere(t, "o mesmo produto", pedir(h, "POST", "/carrinho", "produto=7&quantidade=1", ana), 303)
	confere(t, "passar de 99", pedir(h, "POST", "/carrinho", "produto=7&quantidade=97", ana), 422)
	w = pedir(h, "GET", "/carrinho", "", ana)
	confere(t, "o carrinho da ana", w, 200, "3 x cafe = R$ 47,70", "10 x pao &lt;doce&gt; = R$ 0,50", "Total: R$ 48,20")
	if s := w.Body.String(); strings.Count(s, "<li>") != 2 || strings.Index(s, "cafe") > strings.Index(s, "pao") {
		t.Errorf("o carrinho precisa de uma <li> por produto, na ordem da loja:\n%s", s)
	}
	confere(t, "GET / da ana", pedir(h, "GET", "/", "", ana), 200, "Carrinho: 13 itens")
	confere(t, "o carrinho do rui", pedir(h, "GET", "/carrinho", "", rui), 200, "1 x cafe", "Total: R$ 15,90")
	confere(t, "esvaziar", pedir(h, "POST", "/carrinho/esvaziar", "", ana), 303)
	confere(t, "depois de esvaziar", pedir(h, "GET", "/carrinho", "", ana), 200, "Carrinho vazio")
	hora = hora.Add(2 * time.Hour)
	confere(t, "depois de 2 horas", pedir(h, "GET", "/carrinho", "", rui), 200, "Carrinho vazio")

	bia := novo("produto=3&quantidade=1")
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			pedir(h, "POST", "/carrinho", "produto=3&quantidade=1", bia)
			pedir(h, "GET", "/carrinho", "", bia)
			pedir(h, "GET", "/", "", bia)
		})
	}
	wg.Wait()
	confere(t, "depois de 40 pedidos juntos", pedir(h, "GET", "/carrinho", "", bia), 200, "41 x pao")
}
