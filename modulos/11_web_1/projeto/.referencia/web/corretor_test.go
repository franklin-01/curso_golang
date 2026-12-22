package web_test

import (
	"errors"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"exemplo.com/mural/mural"
	"exemplo.com/mural/web"
)

func campos(autor, texto string) string {
	return url.Values{"autor": {autor}, "texto": {texto}}.Encode()
}

func TestCorretor(t *testing.T) {
	a, err := mural.Abrir(filepath.Join(t.TempDir(), "m.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := web.Novo(a, func() time.Time { return time.Date(2026, 3, 10, 15, 4, 0, 0, time.UTC) })
	confere(t, "mural vazio", pedir(h, "GET", "/", ""), 200, `name="autor"`, `name="texto"`, `name="busca"`)
	w := pedir(h, "POST", "/recados", campos("Ana", "<b>oi</b>"))
	confere(t, "POST /recados", w, 303)
	if w.Header().Get("Location") != "/" {
		t.Errorf("o Location e %q", w.Header().Get("Location"))
	}
	w = pedir(h, "GET", "/", "")
	confere(t, "GET /", w, 200, "<article", "<strong>Ana</strong>", "10/03/2026 15:04", "&lt;b&gt;oi&lt;/b&gt;", "/recados/1/apagar")
	confere(t, "com erros", pedir(h, "POST", "/recados", campos("", strings.Repeat("a", 301))), 422, "campo obrigatorio", "maximo de 300 caracteres", strings.Repeat("a", 301))
	confere(t, "o autor volta no campo", pedir(h, "POST", "/recados", campos("Rui", "")), 422, `value="Rui"`)
	for range 11 {
		pedir(h, "POST", "/recados", campos("Bia", "pao"))
	}
	if n := strings.Count(pedir(h, "GET", "/", "").Body.String(), "<article"); n != 5 {
		t.Errorf("a primeira pagina tem %d recados; o certo e 5", n)
	}
	w = pedir(h, "GET", "/?pagina=2", "")
	confere(t, "pagina 2", w, 200, "mais novos", "mais antigos")
	w = pedir(h, "GET", "/?pagina=3", "")
	confere(t, "pagina 3", w, 200, "mais novos")
	if strings.Contains(w.Body.String(), "mais antigos") {
		t.Error("na ultima pagina, nao ha mais antigos")
	}
	w = pedir(h, "GET", "/?busca=PAO", "")
	confere(t, "busca", w, 200, `value="PAO"`, "busca=PAO", "mais antigos")
	for _, p := range []string{"0", "4", "x", "-1"} {
		confere(t, "pagina "+p, pedir(h, "GET", "/?pagina="+p, ""), 404)
	}
	confere(t, "apagar", pedir(h, "POST", "/recados/1/apagar", ""), 303)
	confere(t, "apagar de novo", pedir(h, "POST", "/recados/1/apagar", ""), 404)
	confere(t, "corpo enorme", pedir(h, "POST", "/recados", campos("a", strings.Repeat("a", 20000))), 413)
	confere(t, "css", pedir(h, "GET", "/estatico/site.css", ""), 200)
}

type quebrado struct{}

func (quebrado) Incluir(mural.Recado) (mural.Recado, error) {
	return mural.Recado{}, errors.New("segredo do disco")
}
func (quebrado) Listar(string, int, int) ([]mural.Recado, int, error) {
	return nil, 0, errors.New("segredo do disco")
}
func (quebrado) Apagar(int) error { return errors.New("segredo do disco") }

func TestCorretorErroInterno(t *testing.T) {
	h := web.Novo(quebrado{}, time.Now)
	for _, p := range [][2]string{{"GET", "/"}, {"POST", "/recados"}, {"POST", "/recados/1/apagar"}} {
		w := pedir(h, p[0], p[1], campos("a", "b"))
		confere(t, p[0]+" "+p[1]+" com o armazem quebrado", w, 500, "erro interno")
		if strings.Contains(w.Body.String(), "segredo") {
			t.Errorf("a resposta mostra os detalhes do erro")
		}
	}
}
