package web_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"exemplo.com/mural/banco"
	"exemplo.com/mural/web"
)

const senha = "cavalo na chuva"

type bancada struct {
	t     *testing.T
	h     http.Handler
	banco *banco.Banco
	hora  time.Time
}

func nova(t *testing.T) *bancada {
	t.Helper()
	b := &bancada{t: t, hora: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	agora := func() time.Time { return b.hora }
	var err error
	if b.banco, err = banco.Abrir(filepath.Join(t.TempDir(), "m.db"), agora); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.banco.Fechar() })
	if b.h, err = web.Novo(b.banco, web.Config{Custo: bcrypt.MinCost, HTTPS: true, Agora: agora}); err != nil {
		t.Fatal(err)
	}
	return b
}

// visitante guarda o cookie da sessao, como um navegador.
type visitante struct {
	b      *bancada
	cookie *http.Cookie
}

// pedir manda os campos (nome, valor, nome, valor...) e confere o status.
func (v *visitante) pedir(status int, metodo, endereco string, campos ...string) *httptest.ResponseRecorder {
	v.b.t.Helper()
	valores := url.Values{}
	for i := 0; i < len(campos); i += 2 {
		valores.Set(campos[i], campos[i+1])
	}
	r := httptest.NewRequest(metodo, endereco, strings.NewReader(valores.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if v.cookie != nil {
		r.AddCookie(v.cookie)
	}
	w := httptest.NewRecorder()
	v.b.h.ServeHTTP(w, r)
	if w.Code != status {
		v.b.t.Errorf("%s %s: status %d; esperado %d", metodo, endereco, w.Code, status)
	}
	for _, c := range w.Result().Cookies() {
		v.cookie = c
	}
	return w
}

// ve confere se a pagina inicial tem o texto.
func (v *visitante) ve(texto string, certo bool) {
	v.b.t.Helper()
	if tem := strings.Contains(v.pedir(200, "GET", "/").Body.String(), texto); tem != certo {
		v.b.t.Errorf("a pagina inicial tem %q = %v; esperado %v", texto, tem, certo)
	}
}

func (b *bancada) cadastrar(nome string) *visitante {
	b.t.Helper()
	v := &visitante{b: b}
	v.pedir(303, "POST", "/cadastro", "nome", nome, "senha", senha)
	return v
}

func TestCadastro(t *testing.T) {
	b := nova(t)
	ana := b.cadastrar("Ana")
	ana.ve(`name="texto"`, true)
	if c := ana.cookie; !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("faltam protecoes no cookie %s", c)
	}
	v := &visitante{b: b}
	v.pedir(200, "GET", "/cadastro")
	v.pedir(422, "POST", "/cadastro", "nome", "ana", "senha", senha)
	v.pedir(422, "POST", "/cadastro", "nome", "x", "senha", senha)
	v.pedir(422, "POST", "/cadastro", "nome", "bia", "senha", "curta")
	v.ve(`name="texto"`, false)
}

func TestEntrarESair(t *testing.T) {
	b := nova(t)
	ana := b.cadastrar("ana")
	antiga := *ana.cookie
	ana.pedir(303, "POST", "/sair")
	ana.ve(`name="texto"`, false)
	(&visitante{b, &antiga}).ve(`name="texto"`, false)
	ana.pedir(200, "GET", "/entrar")
	ana.pedir(303, "POST", "/entrar", "nome", "ana", "senha", senha)
	ana.ve(`name="texto"`, true)
	if ana.cookie.Value == antiga.Value {
		t.Error("o login repetiu o codigo da sessao")
	}
}

func TestLoginErrado(t *testing.T) {
	b := nova(t)
	b.cadastrar("ana")
	v := &visitante{b: b}
	um := v.pedir(422, "POST", "/entrar", "nome", "ana", "senha", "errada").Body.String()
	outro := v.pedir(422, "POST", "/entrar", "nome", "bia", "senha", "errada").Body.String()
	if strings.Replace(um, `value="ana"`, `value="bia"`, 1) != outro {
		t.Error("a resposta entrega quais contas existem")
	}
}

func TestTranca(t *testing.T) {
	b := nova(t)
	b.cadastrar("ana")
	v := &visitante{b: b}
	for range 5 {
		v.pedir(422, "POST", "/entrar", "nome", "ana", "senha", "errada")
	}
	if s := v.pedir(429, "POST", "/entrar", "nome", "ana", "senha", senha).Header().Get("Retry-After"); s != "60" {
		t.Errorf("Retry-After = %q; esperado 60", s)
	}
	b.hora = b.hora.Add(time.Minute)
	v.pedir(303, "POST", "/entrar", "nome", "ana", "senha", senha)
}

func TestRecados(t *testing.T) {
	b := nova(t)
	ana, bia, ninguem := b.cadastrar("ana"), b.cadastrar("bia"), &visitante{b: b}
	ninguem.pedir(303, "POST", "/recados", "texto", "x")
	ana.pedir(422, "POST", "/recados", "texto", " ")
	ana.pedir(303, "POST", "/recados", "texto", "<b>oi</b>")
	ninguem.ve("&lt;b&gt;oi", true)
	ana.ve("/recados/1/apagar", true)
	bia.ve("/recados/1/apagar", false)
	bia.pedir(403, "POST", "/recados/1/apagar")
	bia.pedir(404, "POST", "/recados/9/apagar")
	ana.pedir(303, "POST", "/recados/1/apagar")
	ana.ve("oi&lt;", false)
}

func TestAdmin(t *testing.T) {
	b := nova(t)
	ana, bia := b.cadastrar("ana"), b.cadastrar("bia")
	ana.pedir(303, "POST", "/recados", "texto", "oi")
	if err := b.banco.TornarAdmin(t.Context(), "bia"); err != nil {
		t.Fatal(err)
	}
	bia.ve("/recados/1/apagar", true)
	bia.pedir(303, "POST", "/recados/1/apagar")
}

func TestPaginas(t *testing.T) {
	b := nova(t)
	ana := b.cadastrar("ana")
	for range 6 {
		ana.pedir(303, "POST", "/recados", "texto", "oi")
	}
	ana.ve("mais antigos", true)
	if s := ana.pedir(200, "GET", "/?pagina=2").Body.String(); strings.Count(s, "<article>") != 1 || !strings.Contains(s, "mais novos") {
		t.Errorf("a pagina 2 veio errada:\n%s", s)
	}
	ana.pedir(404, "GET", "/?pagina=3")
	ana.pedir(404, "GET", "/?pagina=x")
}

func TestTrocarSenha(t *testing.T) {
	b := nova(t)
	ana, outra := b.cadastrar("ana"), &visitante{b: b}
	outra.pedir(303, "POST", "/entrar", "nome", "ana", "senha", senha)
	ana.pedir(422, "POST", "/senha", "atual", "x", "nova", "uma senha nova")
	ana.pedir(422, "POST", "/senha", "atual", senha, "nova", "curta")
	ana.pedir(303, "POST", "/senha", "atual", senha, "nova", "uma senha nova")
	ana.ve(`name="texto"`, true)
	outra.ve(`name="texto"`, false)
	outra.pedir(303, "POST", "/entrar", "nome", "ana", "senha", "uma senha nova")
}

func TestOutroSite(t *testing.T) {
	b := nova(t)
	r := httptest.NewRequest("POST", "/sair", nil)
	r.Header.Set("Origin", "https://mau.example")
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	if w.Code != 403 || w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("Strict-Transport-Security") == "" {
		t.Errorf("status %d, cabecalhos %v", w.Code, w.Header())
	}
}

func TestErros(t *testing.T) {
	b := nova(t)
	ana := b.cadastrar("ana")
	ana.pedir(413, "POST", "/recados", "texto", strings.Repeat("a", 11000))
	ana.pedir(200, "GET", "/estatico/site.css")
	b.banco.Fechar()
	if s := ana.pedir(500, "GET", "/").Body.String(); s != "erro interno\n" {
		t.Errorf("com o banco fechado, veio %q", s)
	}
}
