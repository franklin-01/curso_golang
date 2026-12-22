package enquete_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// pedir manda um pedido de mentira para h, sem usar a rede. Os cabecalhos
// tem o formato "Nome: valor".
func pedir(h http.Handler, metodo, url, corpo string, cabecalhos ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(metodo, url, strings.NewReader(corpo))
	if metodo == http.MethodPost {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for _, c := range cabecalhos {
		nome, valor, _ := strings.Cut(c, ": ")
		r.Header.Set(nome, valor)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// confere olha o status e procura cada texto no corpo da resposta.
func confere(t *testing.T, pedido string, w *httptest.ResponseRecorder, status int, textos ...string) {
	t.Helper()
	if w.Code != status {
		t.Errorf("%s: o status foi %d; o certo e %d", pedido, w.Code, status)
	}
	for _, texto := range textos {
		if !strings.Contains(w.Body.String(), texto) {
			t.Errorf("%s: falta %q na resposta:\n%s", pedido, texto, w.Body.String())
		}
	}
}
