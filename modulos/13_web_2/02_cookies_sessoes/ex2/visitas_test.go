package visitas

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func cookies(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var partes []string
	for _, c := range w.Result().Cookies() {
		if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
			t.Errorf("faltam protecoes no cookie %s", c)
		}
		partes = append(partes, fmt.Sprintf("%s=%s/%d", c.Name, c.Value, c.MaxAge))
	}
	return strings.Join(partes, " ")
}

func TestVisitas(t *testing.T) {
	hora := time.Date(2026, 3, 10, 15, 4, 0, 0, time.UTC)
	h := Novo(func() time.Time { return hora })
	w := pedir(h, "GET", "/", "")
	confere(t, "a primeira visita", w, 200, "Bem-vindo!")
	if s := cookies(t, w); s != "visitas=1/2592000 ultima=1773155040/2592000" && s != "ultima=1773155040/2592000 visitas=1/2592000" {
		t.Errorf("os cookies da primeira visita foram %s", s)
	}
	hora = hora.Add(26 * time.Hour)
	w = pedir(h, "GET", "/", "", "Cookie: visitas=1; ultima=1773155040")
	confere(t, "a segunda visita", w, 200, "Visita 2. A anterior foi em 10/03/2026 15:04.")
	if s := cookies(t, w); !strings.Contains(s, "visitas=2/") || !strings.Contains(s, "ultima=1773248640/") {
		t.Errorf("os cookies da segunda visita foram %s", s)
	}
	for _, c := range []string{"visitas=5", "ultima=1773155040", "visitas=x; ultima=1773155040", "visitas=5; ultima=x", "visitas=-3; ultima=1773155040", "visitas=1000001; ultima=1773155040", "visitas=0; ultima=1773155040"} {
		w := pedir(h, "GET", "/", "", "Cookie: "+c)
		confere(t, "com os cookies "+c, w, 200, "Bem-vindo!")
		if s := cookies(t, w); !strings.Contains(s, "visitas=1/") {
			t.Errorf("com os cookies %s, os novos foram %s", c, s)
		}
	}
	w = pedir(h, "POST", "/esquecer", "")
	confere(t, "POST /esquecer", w, 303)
	if s := cookies(t, w); !strings.Contains(s, "visitas=/-1") || !strings.Contains(s, "ultima=/-1") {
		t.Errorf("POST /esquecer mandou os cookies %s; o certo e apagar os dois", s)
	}
}
