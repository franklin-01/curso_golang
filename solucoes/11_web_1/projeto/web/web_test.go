package web_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"exemplo.com/mural/mural"
	"exemplo.com/mural/web"
)

func agora() time.Time { return time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC) }

func novo(t *testing.T) http.Handler {
	t.Helper()
	a, err := mural.Abrir(filepath.Join(t.TempDir(), "m.json"))
	if err != nil {
		t.Fatal(err)
	}
	return web.Novo(a, agora)
}

func deve(t *testing.T, h http.Handler, metodo, url, corpo string, status int, textos ...string) {
	t.Helper()
	r := httptest.NewRequest(metodo, url, strings.NewReader(corpo))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Errorf("%s %s: status %d; esperado %d", metodo, url, w.Code, status)
	}
	for _, texto := range textos {
		if !strings.Contains(w.Body.String(), texto) {
			t.Errorf("%s %s: falta %q em:\n%s", metodo, url, texto, w.Body.String())
		}
	}
}

func TestRecado(t *testing.T) {
	h := novo(t)
	deve(t, h, "GET", "/", "", 200, "Nenhum recado.")
	deve(t, h, "POST", "/recados", "autor=Ana&texto=oi", 303)
	deve(t, h, "GET", "/", "", 200, "<strong>Ana</strong>", "02/01/2026 03:04")
	deve(t, h, "GET", "/?busca=zz", "", 200, "Nenhum recado.")
	deve(t, h, "POST", "/recados/1/apagar", "", 303)
	deve(t, h, "POST", "/recados/1/apagar", "", 404)
	deve(t, h, "POST", "/recados/x/apagar", "", 404)
}

func TestErros(t *testing.T) {
	h := novo(t)
	deve(t, h, "POST", "/recados", "autor=&texto=oi", 422, "campo obrigatorio", ">oi</textarea>")
	deve(t, h, "POST", "/recados", "autor=a&texto="+strings.Repeat("a", 11000), 413)
	deve(t, h, "GET", "/?pagina=2", "", 404)
	deve(t, h, "GET", "/?pagina=x", "", 404)
}

func TestPaginas(t *testing.T) {
	h := novo(t)
	for range 6 {
		deve(t, h, "POST", "/recados", "autor=a&texto=b", 303)
	}
	deve(t, h, "GET", "/", "", 200, "/?pagina=2")
	deve(t, h, "GET", "/?pagina=2&busca=b", "", 200, "busca=b&amp;pagina=1")
}

func TestEstatico(t *testing.T) { deve(t, novo(t), "GET", "/estatico/site.css", "", 200) }

type quebrado struct{}

var errDisco = errors.New("disco cheio")

func (quebrado) Incluir(mural.Recado) (mural.Recado, error)           { return mural.Recado{}, errDisco }
func (quebrado) Listar(string, int, int) ([]mural.Recado, int, error) { return nil, 0, errDisco }
func (quebrado) Apagar(int) error                                     { return errDisco }

func TestArmazemQuebrado(t *testing.T) {
	h := web.Novo(quebrado{}, agora)
	deve(t, h, "GET", "/", "", 500, "erro interno")
	deve(t, h, "POST", "/recados", "autor=a&texto=b", 500, "erro interno")
	deve(t, h, "POST", "/recados/1/apagar", "", 500, "erro interno")
}
