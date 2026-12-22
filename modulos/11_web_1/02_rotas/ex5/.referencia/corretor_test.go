package chaves_test

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"chaves"
)

func etag(t *testing.T, pedido string, w *httptest.ResponseRecorder, certo string) {
	t.Helper()
	if e := w.Header().Get("ETag"); e != certo {
		t.Errorf("%s: a ETag e %s; o certo e %s", pedido, e, certo)
	}
}

func TestCorretor(t *testing.T) {
	h := chaves.Novo()
	w := pedir(h, "PUT", "/chaves/config/cor", "azul")
	confere(t, "PUT nova", w, 201)
	etag(t, "PUT nova", w, `"1"`)
	w = pedir(h, "GET", "/chaves/config/cor", "")
	confere(t, "GET", w, 200, "azul")
	etag(t, "GET", w, `"1"`)
	w = pedir(h, "PUT", "/chaves/config/cor", "verde", `If-Match: "1"`)
	confere(t, "PUT com a versao certa", w, 204)
	etag(t, "PUT com a versao certa", w, `"2"`)
	confere(t, "PUT com a versao velha", pedir(h, "PUT", "/chaves/config/cor", "x", `If-Match: "1"`), 412)
	confere(t, "PUT com If-Match em chave ausente", pedir(h, "PUT", "/chaves/nada", "x", `If-Match: "1"`), 412)
	confere(t, "GET depois do 412", pedir(h, "GET", "/chaves/config/cor", ""), 200, "verde")
	w = pedir(h, "GET", "/chaves/config/cor", "", `If-None-Match: "2"`)
	confere(t, "GET com If-None-Match igual", w, 304)
	if w.Body.Len() != 0 {
		t.Errorf("um 304 nao tem corpo")
	}
	confere(t, "GET com If-None-Match velho", pedir(h, "GET", "/chaves/config/cor", "", `If-None-Match: "1"`), 200, "verde")
	pedir(h, "PUT", "/chaves/config/a", "1")
	pedir(h, "PUT", "/chaves/z", "")
	if r := pedir(h, "GET", "/chaves", "").Body.String(); r != "config/a\nconfig/cor\nz\n" {
		t.Errorf("a lista foi:\n%s", r)
	}
	if r := pedir(h, "GET", "/chaves?prefixo=config/", "").Body.String(); r != "config/a\nconfig/cor\n" {
		t.Errorf("a lista com prefixo foi:\n%s", r)
	}
	confere(t, "GET de um texto vazio", pedir(h, "GET", "/chaves/z", ""), 200)
	confere(t, "PUT grande", pedir(h, "PUT", "/chaves/z", strings.Repeat("a", 1001)), 413)
	confere(t, "PUT de 1000", pedir(h, "PUT", "/chaves/y", strings.Repeat("a", 1000)), 201)
	confere(t, "PUT sem chave", pedir(h, "PUT", "/chaves/", "a"), 400)
	confere(t, "DELETE com a versao velha", pedir(h, "DELETE", "/chaves/config/cor", "", `If-Match: "1"`), 412)
	confere(t, "DELETE", pedir(h, "DELETE", "/chaves/config/cor", "", `If-Match: "2"`), 204)
	confere(t, "DELETE de novo", pedir(h, "DELETE", "/chaves/config/cor", ""), 404)
	confere(t, "GET do apagado", pedir(h, "GET", "/chaves/config/cor", ""), 404)
	if r := pedir(h, "GET", "/chaves", "").Body.String(); strings.Contains(r, "cor") {
		t.Errorf("a chave apagada continua na lista")
	}
	w = pedir(h, "PUT", "/chaves/config/cor", "roxo")
	confere(t, "criar de novo", w, 201)
	etag(t, "criar de novo", w, `"3"`)
}

func TestCorretorDisputa(t *testing.T) {
	h := chaves.Novo()
	pedir(h, "PUT", "/chaves/n", "0")
	var wg sync.WaitGroup
	ganhou := make([]bool, 50)
	for i := range ganhou {
		wg.Go(func() {
			ganhou[i] = pedir(h, "PUT", "/chaves/n", fmt.Sprint(i), `If-Match: "1"`).Code == 204
		})
	}
	wg.Wait()
	n := 0
	for _, g := range ganhou {
		if g {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d pedidos com a mesma versao conseguiram gravar; o certo e 1", n)
	}
}
