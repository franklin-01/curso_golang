package tema

import (
	"net/http"
	"testing"
)

func TestTema(t *testing.T) {
	h := Novo()
	for cabecalho, certo := range map[string]string{"": "claro", "Cookie: tema=escuro": "escuro", "Cookie: tema=claro": "claro", "Cookie: tema=azul": "claro", "Cookie: outro=escuro": "claro"} {
		confere(t, "GET / com "+cabecalho, pedir(h, "GET", "/", "", cabecalho), 200, `class="`+certo+`"`)
	}
	w := pedir(h, "POST", "/tema", "tema=escuro")
	confere(t, "POST /tema", w, 303)
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("POST /tema mandou %d cookies; o certo e 1", len(cookies))
	}
	c := cookies[0]
	if c.Name != "tema" || c.Value != "escuro" || c.Path != "/" || c.MaxAge != 31536000 || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("o cookie foi %s", c)
	}
	if l := w.Header().Get("Location"); l != "/" {
		t.Errorf("o Location e %q", l)
	}
	w = pedir(h, "POST", "/tema", "tema=azul")
	confere(t, "POST /tema com azul", w, 422)
	if len(w.Result().Cookies()) != 0 {
		t.Errorf("um tema desconhecido foi gravado")
	}
}
