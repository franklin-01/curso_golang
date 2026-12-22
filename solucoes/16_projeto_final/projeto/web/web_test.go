package web_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"exemplo.com/financas/banco"
	"exemplo.com/financas/web"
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
	b := &bancada{t: t, hora: time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)}
	agora := func() time.Time { return b.hora }
	var err error
	if b.banco, err = banco.Abrir(filepath.Join(t.TempDir(), "f.db"), agora); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.banco.Fechar() })
	if b.h, err = web.Novo(b.banco, web.Config{Custo: bcrypt.MinCost, HTTPS: true, Agora: agora}); err != nil {
		t.Fatal(err)
	}
	return b
}

// visitante guarda o cookie, como um navegador, e talvez um token.
type visitante struct {
	b      *bancada
	cookie *http.Cookie
	token  string
}

func (v *visitante) fazer(status int, r *http.Request) *httptest.ResponseRecorder {
	v.b.t.Helper()
	if v.cookie != nil {
		r.AddCookie(v.cookie)
	}
	if v.token != "" {
		r.Header.Set("Authorization", "Bearer "+v.token)
	}
	w := httptest.NewRecorder()
	v.b.h.ServeHTTP(w, r)
	if w.Code != status {
		v.b.t.Errorf("%s %s: status %d; esperado %d", r.Method, r.URL, w.Code, status)
	}
	for _, c := range w.Result().Cookies() {
		v.cookie = c
	}
	return w
}

// pedir manda os campos (nome, valor, nome, valor...).
func (v *visitante) pedir(status int, metodo, endereco string, campos ...string) *httptest.ResponseRecorder {
	v.b.t.Helper()
	valores := url.Values{}
	for i := 0; i < len(campos); i += 2 {
		valores.Set(campos[i], campos[i+1])
	}
	r := httptest.NewRequest(metodo, endereco, strings.NewReader(valores.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return v.fazer(status, r)
}

// api manda um JSON, e confere a resposta inteira se certo nao e "".
func (v *visitante) api(status int, metodo, endereco, corpo, certo string) {
	v.b.t.Helper()
	w := v.fazer(status, httptest.NewRequest(metodo, endereco, strings.NewReader(corpo)))
	if s := strings.TrimSpace(w.Body.String()); certo != "" && s != certo {
		v.b.t.Errorf("%s %s respondeu\n%s\nesperado\n%s", metodo, endereco, s, certo)
	}
	if status >= 400 && !strings.HasPrefix(w.Body.String(), `{"erro":`) {
		v.b.t.Errorf("%s %s: o erro nao e JSON: %s", metodo, endereco, w.Body)
	}
}

func (v *visitante) ve(endereco, texto string, certo bool) {
	v.b.t.Helper()
	if s := v.pedir(200, "GET", endereco).Body.String(); strings.Contains(s, texto) != certo {
		v.b.t.Errorf("%s tem %q = %v; esperado %v", endereco, texto, !certo, certo)
	}
}

func (b *bancada) cadastrar(nome string) *visitante {
	b.t.Helper()
	v := &visitante{b: b}
	v.pedir(303, "POST", "/cadastro", "nome", nome, "senha", senha)
	return v
}

func (v *visitante) lancar(data, descricao, categoria, valor, tipo string) {
	v.b.t.Helper()
	v.pedir(303, "POST", "/lancamentos", "data", data, "descricao", descricao, "categoria", categoria, "valor", valor, "tipo", tipo)
}

func TestExigeLogin(t *testing.T) {
	b := nova(t)
	v := &visitante{b: b}
	for _, p := range []string{"GET /", "GET /conta", "GET /exportar", "POST /lancamentos", "POST /lancamentos/1/apagar", "POST /limites", "POST /tokens", "POST /tokens/apagar", "POST /conta"} {
		metodo, caminho, _ := strings.Cut(p, " ")
		if w := v.pedir(303, metodo, caminho); w.Header().Get("Location") != "/entrar" {
			t.Errorf("%s foi para %q", p, w.Header().Get("Location"))
		}
	}
}

func TestMesInteiro(t *testing.T) {
	ana := nova(t).cadastrar("ana")
	ana.lancar("2026-03-05", "aluguel", "Casa", "1.000,00", "despesa")
	ana.lancar("2026-03-01", "trabalho", "salario", "3000", "receita")
	ana.lancar("2026-02-28", "<b>antigo</b>", "casa", "5", "despesa")
	for _, s := range []string{"R$ 1.000,00", "R$ 3.000,00", "R$ 2.000,00", "mes=2026-02", "mes=2026-04", ">casa<"} {
		ana.ve("/", s, true)
	}
	ana.ve("/", "antigo", false)
	ana.ve("/?mes=2026-02", "&lt;b&gt;antigo", true)
	ana.pedir(404, "GET", "/?mes=x")
}

func TestLancamentoErrado(t *testing.T) {
	ana := nova(t).cadastrar("ana")
	for _, c := range [][]string{
		{"data", "x", "descricao", "guardada", "categoria", "c", "valor", "1", "tipo", "despesa"},
		{"data", "2026-03-01", "descricao", "guardada", "categoria", "", "valor", "1", "tipo", "despesa"},
		{"data", "2026-03-01", "descricao", "guardada", "categoria", "c", "valor", "-1", "tipo", "receita"},
		{"data", "2026-03-01", "descricao", "guardada", "categoria", "c", "valor", "0", "tipo", "despesa"},
		{"data", "2026-03-01", "descricao", "guardada", "categoria", "c", "valor", "1", "tipo", "x"},
	} {
		if s := ana.pedir(422, "POST", "/lancamentos", c...).Body.String(); !strings.Contains(s, `value="guardada"`) || !strings.Contains(s, `class="erro"`) {
			t.Errorf("com %q, o formulario perdeu os campos ou o erro", c)
		}
	}
}

func TestUmNaoMexeNoDoOutro(t *testing.T) {
	b := nova(t)
	ana, bia := b.cadastrar("ana"), b.cadastrar("bia")
	ana.lancar("2026-03-05", "segredo", "casa", "10", "despesa")
	bia.ve("/", "segredo", false)
	bia.pedir(404, "POST", "/lancamentos/1/apagar")
	ana.ve("/", "segredo", true)
	ana.pedir(303, "POST", "/lancamentos/1/apagar", "mes", "2026-03")
	ana.ve("/", "segredo", false)
	ana.pedir(404, "POST", "/lancamentos/x/apagar")
}

func TestLimites(t *testing.T) {
	ana := nova(t).cadastrar("ana")
	ana.lancar("2026-03-05", "x", "lazer", "10", "despesa")
	ana.ve("/", "<progress", false)
	ana.pedir(303, "POST", "/limites", "categoria", " Lazer", "valor", "9,99")
	ana.ve("/", "<progress", true)
	ana.ve("/", "passou", true)
	ana.pedir(303, "POST", "/limites", "categoria", "lazer", "valor", "")
	ana.ve("/", "<progress", false)
	ana.pedir(422, "POST", "/limites", "categoria", "", "valor", "5")
	ana.pedir(422, "POST", "/limites", "categoria", "a", "valor", "-5")
}

func TestExportar(t *testing.T) {
	ana := nova(t).cadastrar("ana")
	ana.lancar("2026-03-05", "dois", "a", "2", "receita")
	ana.lancar("2026-03-01", "um", "a", "1", "despesa")
	w := ana.pedir(200, "GET", "/exportar?mes=2026-03")
	if s := w.Body.String(); s != "data;descricao;categoria;valor\n2026-03-01;um;a;-1,00\n2026-03-05;dois;a;2,00\n" || w.Header().Get("Content-Disposition") != `attachment; filename="financas-2026-03.csv"` {
		t.Errorf("veio %q, %v", s, w.Header())
	}
	ana.pedir(404, "GET", "/exportar?mes=x")
}

func TestSenhasESessoes(t *testing.T) {
	b := nova(t)
	ana, outra := b.cadastrar("ana"), &visitante{b: b}
	if c := ana.cookie; !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
		t.Errorf("faltam protecoes no cookie %s", c)
	}
	outra.pedir(422, "POST", "/cadastro", "nome", "ana", "senha", senha)
	outra.pedir(303, "POST", "/entrar", "nome", "ana", "senha", senha)
	ana.pedir(422, "POST", "/conta", "atual", "x", "nova", "uma senha nova")
	ana.pedir(303, "POST", "/conta", "atual", senha, "nova", "uma senha nova")
	ana.pedir(200, "GET", "/conta")
	outra.pedir(303, "GET", "/conta")
	ana.pedir(303, "POST", "/sair")
	ana.pedir(303, "GET", "/")
}

func TestTranca(t *testing.T) {
	b := nova(t)
	b.cadastrar("ana")
	v := &visitante{b: b}
	for range 5 {
		v.pedir(422, "POST", "/entrar", "nome", "ana", "senha", "errada")
	}
	v.pedir(429, "POST", "/entrar", "nome", "ana", "senha", senha)
	b.hora = b.hora.Add(time.Minute)
	v.pedir(303, "POST", "/entrar", "nome", "ana", "senha", senha)
}

func TestOutroSiteECorpoGrande(t *testing.T) {
	ana := nova(t).cadastrar("ana")
	r := httptest.NewRequest("POST", "/sair", nil)
	r.Header.Set("Origin", "https://mau.example")
	if w := ana.fazer(403, r); w.Header().Get("Content-Security-Policy") == "" {
		t.Error("falta a Content-Security-Policy")
	}
	ana.pedir(413, "POST", "/lancamentos", "descricao", strings.Repeat("a", 11000))
}

// comToken devolve um visitante que so tem o token.
func (v *visitante) comToken() *visitante {
	v.b.t.Helper()
	token := regexp.MustCompile(`fin_[A-Z2-7]{26}`).FindString(v.pedir(200, "POST", "/tokens").Body.String())
	if token == "" {
		v.b.t.Fatal("a pagina nao mostrou o token")
	}
	return &visitante{b: v.b, token: token}
}

func TestAPI(t *testing.T) {
	b := nova(t)
	ana, bia := b.cadastrar("ana").comToken(), b.cadastrar("bia").comToken()
	const um = `{"id":1,"data":"2026-03-05","descricao":"feira","categoria":"mercado","centavos":-500}`
	ana.api(200, "GET", "/api/lancamentos", "", `{"itens":[]}`)
	ana.api(201, "POST", "/api/lancamentos", `{"data":"2026-03-05","descricao":" feira ","categoria":"Mercado","centavos":-500}`, um)
	ana.api(200, "GET", "/api/lancamentos?mes=2026-03", "", `{"itens":[`+um+`]}`)
	ana.api(200, "GET", "/api/resumo?mes=2026-03", "", `{"receitas":0,"despesas":500,"saldo":-500,"gastos":[{"categoria":"mercado","centavos":500,"limite":0}]}`)
	bia.api(200, "GET", "/api/resumo?mes=2026-03", "", `{"receitas":0,"despesas":0,"saldo":0,"gastos":[]}`)
	bia.api(404, "DELETE", "/api/lancamentos/1", "", "")
	ana.api(204, "DELETE", "/api/lancamentos/1", "", "")
	ana.api(404, "DELETE", "/api/lancamentos/1", "", "")
}

func TestAPIErros(t *testing.T) {
	ana := nova(t).cadastrar("ana").comToken()
	for corpo, status := range map[string]int{"": 400, "{": 400, `{"x":1}`: 400, `{}`: 422, `{"data":"2026-03-01"}`: 422, `{"descricao":"` + strings.Repeat("a", 11000) + `"}`: 413} {
		ana.api(status, "POST", "/api/lancamentos", corpo, "")
	}
	ana.api(422, "GET", "/api/lancamentos?mes=x", "", "")
	ana.api(422, "GET", "/api/resumo?mes=x", "", "")
	ana.api(404, "GET", "/api/nada", "", "")
}

func TestTokenECookieNaoSeMisturam(t *testing.T) {
	b := nova(t)
	ana := b.cadastrar("ana")
	soToken := ana.comToken()
	ana.api(401, "GET", "/api/resumo", "", "")
	soToken.pedir(303, "GET", "/")
	ana.pedir(303, "POST", "/tokens/apagar")
	soToken.api(401, "GET", "/api/resumo", "", "")
}

func TestErroInterno(t *testing.T) {
	b := nova(t)
	ana := b.cadastrar("ana")
	soToken := ana.comToken()
	b.banco.Fechar()
	if s := ana.pedir(500, "GET", "/").Body.String(); s != "erro interno\n" {
		t.Errorf("veio %q", s)
	}
	soToken.api(500, "GET", "/api/resumo", "", `{"erro":"erro interno"}`)
}
