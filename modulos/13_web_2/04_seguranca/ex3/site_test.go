package site

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func preparar(t *testing.T) (s *Site, ana, bia string) {
	t.Helper()
	base := t.TempDir()
	pasta := filepath.Join(base, "publico")
	os.Mkdir(pasta, 0o755)
	os.WriteFile(filepath.Join(pasta, "regras.txt"), []byte("as regras"), 0o600)
	os.WriteFile(filepath.Join(base, "segredo.txt"), []byte("o segredo"), 0o600)
	s, err := Novo(filepath.Join(base, "s.db"), pasta, func(nome, senha string) bool { return senha == "senha de "+nome })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Fechar() })
	ana, bia = entrar(t, s, "ana").String(), entrar(t, s, "bia").String()
	ana, _, _ = strings.Cut(ana, ";")
	bia, _, _ = strings.Cut(bia, ";")
	return s, "Cookie: " + ana, "Cookie: " + bia
}

func entrar(t *testing.T, s *Site, nome string) *http.Cookie {
	t.Helper()
	w := pedir(s, "POST", "/entrar", "nome="+nome+"&senha=senha+de+"+nome)
	confere(t, "POST /entrar", w, 303)
	cs := w.Result().Cookies()
	if len(cs) != 1 {
		t.Fatalf("POST /entrar mandou %d cookies; o certo e 1", len(cs))
	}
	return cs[0]
}

func TestAindaFunciona(t *testing.T) {
	s, ana, bia := preparar(t)
	confere(t, "senha errada", pedir(s, "POST", "/entrar", "nome=ana&senha=x"), 422)
	w := pedir(s, "POST", "/entrar", "nome=ana&senha=senha+de+ana&volta=/busca%3Fq%3Dx")
	if l := w.Header().Get("Location"); l != "/busca?q=x" {
		t.Errorf("a volta para uma pagina do site foi para %q", l)
	}
	confere(t, "sem login", pedir(s, "GET", "/busca", ""), 401)
	confere(t, "criar", pedir(s, "POST", "/recados", "texto=comprar+50%25+de+pao", ana), 303)
	confere(t, "criar", pedir(s, "POST", "/recados", "texto=ligar", ana), 303)
	confere(t, "criar", pedir(s, "POST", "/recados", "texto=da+bia", bia), 303)
	w = pedir(s, "GET", "/busca?q=pao", "", ana)
	confere(t, "busca", w, 200, "Busca: pao", "comprar 50% de pao", "/recados/1/apagar")
	if strings.Contains(w.Body.String(), "ligar") {
		t.Errorf("a busca por pao trouxe outros recados")
	}
	confere(t, "busca de tudo", pedir(s, "GET", "/busca", "", ana), 200, "comprar", "ligar")
	confere(t, "ver", pedir(s, "GET", "/recados/2", "", ana), 200, "ligar")
	confere(t, "arquivo", pedir(s, "GET", "/arquivo?nome=regras.txt", ""), 200, "as regras")
	confere(t, "arquivo que nao existe", pedir(s, "GET", "/arquivo?nome=x", ""), 404)
	confere(t, "apagar", pedir(s, "POST", "/recados/2/apagar", "", ana), 303)
	confere(t, "ver depois de apagar", pedir(s, "GET", "/recados/2", "", ana), 404)
}

func TestInjecaoDeSQL(t *testing.T) {
	s, ana, bia := preparar(t)
	pedir(s, "POST", "/recados", "texto=segredo+da+bia", bia)
	w := pedir(s, "GET", "/busca?q="+url.QueryEscape("' OR 1=1 --"), "", ana)
	confere(t, "a busca com aspas", w, 200)
	if strings.Contains(w.Body.String(), "segredo da bia") {
		t.Errorf("a busca mostrou os recados de outra pessoa")
	}
}

func TestXSS(t *testing.T) {
	s, ana, _ := preparar(t)
	pedir(s, "POST", "/recados", "texto="+url.QueryEscape("<script>a</script>"), ana)
	w := pedir(s, "GET", "/busca?q="+url.QueryEscape("<script>"), "", ana)
	confere(t, "a busca com marcacao", w, 200, "&lt;script&gt;a&lt;/script&gt;")
	if strings.Contains(w.Body.String(), "<script>") {
		t.Errorf("o texto do visitante virou marcacao")
	}
}

func TestCaminho(t *testing.T) {
	s, _, _ := preparar(t)
	for _, nome := range []string{"../segredo.txt", "x/../../segredo.txt", "/etc/passwd", "."} {
		if w := pedir(s, "GET", "/arquivo?nome="+url.QueryEscape(nome), ""); w.Code != 404 {
			t.Errorf("o arquivo %q respondeu %d; o certo e 404", nome, w.Code)
		}
	}
}

func TestRedirecionamento(t *testing.T) {
	s, _, _ := preparar(t)
	for _, volta := range []string{"https://mau.example/", "//mau.example", `/\mau.example`} {
		w := pedir(s, "POST", "/entrar", "nome=ana&senha=senha+de+ana&volta="+url.QueryEscape(volta))
		if l := w.Header().Get("Location"); l != "/busca" {
			t.Errorf("com volta=%s, o login foi para %q; o certo e /busca", volta, l)
		}
	}
}

func TestSessao(t *testing.T) {
	s, _, _ := preparar(t)
	a, b := entrar(t, s, "ana"), entrar(t, s, "ana")
	if len(a.Value) < 20 || a.Value == b.Value {
		t.Errorf("os codigos %q e %q sao faceis de adivinhar", a.Value, b.Value)
	}
	if !a.HttpOnly || a.SameSite != http.SameSiteLaxMode && a.SameSite != http.SameSiteStrictMode {
		t.Errorf("faltam protecoes no cookie: %s", a)
	}
}

func TestDono(t *testing.T) {
	s, ana, bia := preparar(t)
	pedir(s, "POST", "/recados", "texto=da+bia", bia)
	confere(t, "ver o recado de outra pessoa", pedir(s, "GET", "/recados/1", "", ana), 404)
	confere(t, "apagar o recado de outra pessoa", pedir(s, "POST", "/recados/1/apagar", "", ana), 404)
	confere(t, "o recado continua la", pedir(s, "GET", "/recados/1", "", bia), 200, "da bia")
}

func TestOutroSite(t *testing.T) {
	s, ana, _ := preparar(t)
	pedir(s, "POST", "/recados", "texto=oi", ana)
	confere(t, "um POST que partiu de outro site", pedir(s, "POST", "/recados/1/apagar", "", ana, "Sec-Fetch-Site: cross-site"), 403)
	if w := pedir(s, "GET", "/recados/1/apagar", "", ana); w.Code < 400 {
		t.Errorf("um GET ainda apaga")
	}
	confere(t, "o recado continua la", pedir(s, "GET", "/recados/1", "", ana), 200, "oi")
}

func TestErroInterno(t *testing.T) {
	s, ana, _ := preparar(t)
	s.Fechar()
	w := pedir(s, "GET", "/busca", "", ana)
	confere(t, "com o banco fechado", w, 500)
	if strings.Contains(w.Body.String(), "sql") {
		t.Errorf("a resposta mostra detalhes do erro: %s", w.Body)
	}
}
