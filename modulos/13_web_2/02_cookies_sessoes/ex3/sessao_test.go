package sessao

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type dados struct{ N int }

func comCookie(c *http.Cookie) *http.Request {
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(c)
	return r
}

func criar(t *testing.T, g *Gerente[dados], n int) *http.Request {
	t.Helper()
	w := httptest.NewRecorder()
	g.Criar(w, dados{n})
	cs := w.Result().Cookies()
	if len(cs) != 1 {
		t.Fatalf("Criar mandou %d cookies; o certo e 1", len(cs))
	}
	c := cs[0]
	if c.Name != "sessao" || len(c.Value) < 26 || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 0 {
		t.Errorf("o cookie da sessao foi %s", c)
	}
	return comCookie(c)
}

func TestSessao(t *testing.T) {
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	g := Novo[dados](time.Hour, func() time.Time { return hora })
	ana, rui := criar(t, g, 1), criar(t, g, 2)
	ler := func(nome string, r *http.Request, certo int, existe bool) {
		t.Helper()
		if d, ok := g.Ler(r); d.N != certo || ok != existe {
			t.Errorf("%s: Ler devolveu %v e %v; o certo e %d e %v", nome, d, ok, certo, existe)
		}
	}
	ler("ana", ana, 1, true)
	ler("rui", rui, 2, true)
	ler("sem cookie", httptest.NewRequest("GET", "/", nil), 0, false)
	ler("um codigo inventado", comCookie(&http.Cookie{Name: "sessao", Value: "x"}), 0, false)
	if !g.Mudar(ana, func(d *dados) { d.N = 10 }) {
		t.Errorf("Mudar devolveu false")
	}
	ler("ana depois de Mudar", ana, 10, true)

	hora = hora.Add(50 * time.Minute)
	ler("ana depois de 50 minutos", ana, 10, true)
	hora = hora.Add(50 * time.Minute)
	ler("ana, que renovou", ana, 10, true)
	ler("rui, que venceu", rui, 0, false)
	if g.Mudar(rui, func(*dados) { t.Errorf("Mudar chamou f com a sessao vencida") }) {
		t.Errorf("Mudar de uma vencida devolveu true")
	}
	criar(t, g, 3)
	hora = hora.Add(59 * time.Minute)
	g.Mudar(ana, func(*dados) {})
	hora = hora.Add(time.Minute)
	ler("ana, que renovou com Mudar", ana, 10, true)

	w := httptest.NewRecorder()
	g.Encerrar(w, ana)
	if cs := w.Result().Cookies(); len(cs) != 1 || cs[0].Name != "sessao" || cs[0].MaxAge != -1 || cs[0].Path != "/" {
		t.Errorf("Encerrar mandou os cookies %v; o certo e apagar o da sessao", cs)
	}
	ler("ana, que saiu", ana, 0, false)
	g.Encerrar(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}

func TestLimpar(t *testing.T) {
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	g := Novo[dados](time.Hour, func() time.Time { return hora })
	for i := range 3 {
		criar(t, g, i)
	}
	hora = hora.Add(time.Hour)
	fica := criar(t, g, 9)
	if n := g.Limpar(); n != 3 {
		t.Errorf("Limpar devolveu %d; o certo e 3", n)
	}
	if n := g.Limpar(); n != 0 {
		t.Errorf("o segundo Limpar devolveu %d", n)
	}
	if d, ok := g.Ler(fica); !ok || d.N != 9 {
		t.Errorf("Limpar tirou uma sessao que ainda valia")
	}
}

func TestJuntos(t *testing.T) {
	g := Novo[dados](time.Hour, time.Now)
	r := criar(t, g, 0)
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			g.Mudar(r, func(d *dados) { d.N++ })
			g.Criar(httptest.NewRecorder(), dados{})
			g.Limpar()
		})
	}
	wg.Wait()
	if d, _ := g.Ler(r); d.N != 100 {
		t.Errorf("100 mudancas ao mesmo tempo deram %d", d.N)
	}
}

func TestOutroTipo(t *testing.T) {
	g := Novo[string](time.Hour, time.Now)
	w := httptest.NewRecorder()
	g.Criar(w, "ana")
	if s, ok := g.Ler(comCookie(w.Result().Cookies()[0])); s != "ana" || !ok {
		t.Errorf("com string, Ler devolveu %q e %v", s, ok)
	}
}
