package cabecalhos

import (
	"fmt"
	"net/http"
	"testing"
)

func TestProteger(t *testing.T) {
	vezes := 0
	site := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { vezes++; fmt.Fprint(w, "ola") })
	h, err := Proteger(site, false, "https://painel.example")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		metodo, a, b string
		status       int
	}{
		{"GET", "", "", 200}, {"POST", "", "", 200}, {"GET", "Sec-Fetch-Site: cross-site", "", 200},
		{"POST", "Sec-Fetch-Site: same-origin", "", 200}, {"POST", "Sec-Fetch-Site: cross-site", "", 403},
		{"DELETE", "Origin: https://mau.example", "", 403}, {"POST", "Origin: http://example.com", "", 200},
		{"POST", "Sec-Fetch-Site: cross-site", "Origin: https://painel.example", 200},
	} {
		antes := vezes
		w := pedir(h, c.metodo, "/", "", c.a, c.b)
		nome := fmt.Sprintf("%s com %q %q", c.metodo, c.a, c.b)
		confere(t, nome, w, c.status)
		if (vezes > antes) != (c.status == 200) {
			t.Errorf("%s: o site atendeu = %v", nome, vezes > antes)
		}
		for cabecalho, certo := range map[string]string{"Content-Security-Policy": "default-src 'self'; frame-ancestors 'none'", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "same-origin", "Strict-Transport-Security": ""} {
			if s := w.Header().Get(cabecalho); s != certo {
				t.Errorf("%s: %s e %q; o certo e %q", nome, cabecalho, s, certo)
			}
		}
	}
	h, _ = Proteger(site, true)
	if s := pedir(h, "GET", "/", "").Header().Get("Strict-Transport-Security"); s != "max-age=31536000" {
		t.Errorf("com https, o Strict-Transport-Security e %q", s)
	}
	if _, err := Proteger(site, false, "painel.example/x"); err == nil {
		t.Errorf("uma origem mal escrita nao deu erro")
	}
}
