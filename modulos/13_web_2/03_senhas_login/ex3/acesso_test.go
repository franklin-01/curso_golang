package acesso

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func destino(t *testing.T, pedido string, w *httptest.ResponseRecorder, certo string) {
	t.Helper()
	confere(t, pedido, w, 303)
	if l := w.Header().Get("Location"); l != certo {
		t.Errorf("%s redirecionou para %q; o certo e %q", pedido, l, certo)
	}
}

func sessao(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Value != "" {
			if !c.HttpOnly {
				t.Errorf("o cookie %s nao tem HttpOnly", c.Name)
			}
			return "Cookie: " + c.Name + "=" + c.Value
		}
	}
	t.Fatalf("a resposta nao trouxe um cookie de sessao: %v", w.Header())
	return ""
}

func TestAcesso(t *testing.T) {
	contas := make(map[string]string)
	for _, nome := range []string{"ana", "bia"} {
		h, _ := bcrypt.GenerateFromPassword([]byte("senha da "+nome), 4)
		contas[nome] = string(h)
	}
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	h := Novo(contas, func() time.Time { return hora })

	destino(t, "GET / sem login", pedir(h, "GET", "/", ""), "/entrar?volta=%2F")
	destino(t, "GET /conta sem login", pedir(h, "GET", "/conta?a=1&b=2", ""), "/entrar?volta=%2Fconta%3Fa%3D1%26b%3D2")
	confere(t, "GET /entrar", pedir(h, "GET", "/entrar?volta=%2Fconta%3Fa%3D1", ""), 200, `name="nome"`, `name="senha"`, `type="password"`, `name="volta"`, `value="/conta?a=1"`)

	w := pedir(h, "POST", "/entrar", "nome=ana%22&senha=senha+da+bia&volta=/conta")
	confere(t, "POST /entrar errado", w, 422, "nome ou senha errados", `value="ana&#34;"`, `value="/conta"`)
	if strings.Contains(w.Body.String(), "senha da bia") || len(w.Result().Cookies()) != 0 {
		t.Errorf("com a senha errada, a resposta mostrou a senha ou criou uma sessao")
	}
	confere(t, "POST /entrar com a senha de outra pessoa", pedir(h, "POST", "/entrar", "nome=ana&senha=senha+da+bia"), 422, `value="ana"`)

	w = pedir(h, "POST", "/entrar", "nome=ana&senha=senha+da+ana&volta=/conta%3Fa%3D1")
	destino(t, "POST /entrar", w, "/conta?a=1")
	ana := sessao(t, w)
	confere(t, "GET / da ana", pedir(h, "GET", "/", "", ana), 200, "Oi, ana", `action="/sair"`)
	confere(t, "GET /conta da ana", pedir(h, "GET", "/conta", "", ana), 200, "A conta de ana")

	for _, volta := range []string{"", "http://mau.example/", "//mau.example", `/\mau.example`, "conta", "javascript:alert(1)"} {
		w := pedir(h, "POST", "/entrar", "nome=bia&senha=senha+da+bia&volta="+url.QueryEscape(volta))
		destino(t, "POST /entrar com volta="+volta, w, "/")
		w = pedir(h, "GET", "/entrar?volta="+url.QueryEscape(volta), "")
		confere(t, "GET /entrar com volta="+volta, w, 200, `value="/"`)
	}

	w = pedir(h, "POST", "/entrar", "nome=bia&senha=senha+da+bia", ana)
	bia := sessao(t, w)
	if bia == ana {
		t.Errorf("o login manteve o codigo da sessao antiga")
	}
	destino(t, "a sessao antiga, depois de outro login", pedir(h, "GET", "/", "", ana), "/entrar?volta=%2F")
	confere(t, "GET / da bia", pedir(h, "GET", "/", "", bia), 200, "Oi, bia")
	destino(t, "POST /sair", pedir(h, "POST", "/sair", "", bia), "/entrar")
	destino(t, "depois de sair", pedir(h, "GET", "/", "", bia), "/entrar?volta=%2F")

	ana = sessao(t, pedir(h, "POST", "/entrar", "nome=ana&senha=senha+da+ana"))
	hora = hora.Add(time.Hour)
	destino(t, "depois de uma hora", pedir(h, "GET", "/", "", ana), "/entrar?volta=%2F")
}
