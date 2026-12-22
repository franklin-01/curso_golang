package porteiro

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestEncadear(t *testing.T) {
	letra := func(s string) Middleware {
		return func(h http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, s)
				h.ServeHTTP(w, r)
				fmt.Fprint(w, s)
			})
		}
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "h") })
	if s := pedir(Encadear(letra("A"), letra("B"), letra("C"))(h), "GET", "/", "").Body.String(); s != "ABChCBA" {
		t.Errorf("Encadear(A, B, C)(h) respondeu %q; o certo e ABChCBA", s)
	}
	if s := pedir(Encadear()(h), "GET", "/", "").Body.String(); s != "h" {
		t.Errorf("Encadear()(h) respondeu %q", s)
	}
}

func TestAPI(t *testing.T) {
	h := API(map[string]string{"k-1": "painel", "k-2": "chefe"})
	for _, c := range []struct {
		url, cabecalho string
		status         int
		resposta       string
	}{
		{"/saude", "", 200, `{"ok":true}`},
		{"/eu", "Authorization: Bearer k-1", 200, `{"nome":"painel"}`},
		{"/eu", "Authorization: bearer k-2", 200, `{"nome":"chefe"}`},
		{"/eu", "", 401, `{"erro":"chave invalida"}`},
		{"/eu", "Authorization: Bearer k-9", 401, `{"erro":"chave invalida"}`},
		{"/eu", "Authorization: Bearer ", 401, `{"erro":"chave invalida"}`},
		{"/eu", "Authorization: Basic k-1", 401, `{"erro":"chave invalida"}`},
		{"/eu", "Authorization: k-1", 401, `{"erro":"chave invalida"}`},
		{"/relatorio", "Authorization: Bearer k-2", 200, `{"total":42}`},
		{"/relatorio", "Authorization: Bearer k-1", 403, `{"erro":"sem permissao"}`},
		{"/relatorio", "", 401, `{"erro":"chave invalida"}`},
	} {
		nome := "GET " + c.url + " com " + c.cabecalho
		w := pedir(h, "GET", c.url, "", c.cabecalho)
		confere(t, nome, w, c.status, c.resposta)
		certo := "no-store"
		if c.url == "/saude" {
			certo = ""
		}
		if s := w.Header().Get("Cache-Control"); s != certo {
			t.Errorf("%s: o Cache-Control e %q; o certo e %q", nome, s, certo)
		}
		if s := w.Header().Get("WWW-Authenticate"); (c.status == 401) != (s == "Bearer") {
			t.Errorf("%s: o WWW-Authenticate e %q", nome, s)
		}
	}
	if s := Quem(context.Background()); s != "" {
		t.Errorf("Quem de um contexto vazio devolveu %q", s)
	}
}

func TestPermitirSozinho(t *testing.T) {
	h := Permitir("chefe")(http.NotFoundHandler())
	confere(t, "Permitir sem ExigirChave", pedir(h, "GET", "/", ""), 403, `{"erro":"sem permissao"}`)
}
