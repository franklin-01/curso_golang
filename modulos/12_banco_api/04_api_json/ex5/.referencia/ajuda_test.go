package trabalhos_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// pedir manda um pedido de mentira para h, sem usar a rede. Os cabecalhos
// tem o formato "Nome: valor".
func pedir(h http.Handler, metodo, url, corpo string, cabecalhos ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(metodo, url, strings.NewReader(corpo))
	r.Header.Set("Content-Type", "application/json")
	for _, c := range cabecalhos {
		nome, valor, _ := strings.Cut(c, ": ")
		r.Header.Set(nome, valor)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// confere compara o status e o JSON da resposta. Os espacos e a ordem dos
// campos nao importam. Com esperado "", so olha o status; com "erro", o
// corpo precisa ser {"erro": "alguma mensagem"}.
func confere(t *testing.T, pedido string, w *httptest.ResponseRecorder, status int, esperado string) {
	t.Helper()
	if w.Code != status {
		t.Errorf("%s: o status foi %d; o certo e %d\n%s", pedido, w.Code, status, w.Body.String())
		return
	}
	if esperado == "" {
		return
	}
	if c := w.Header().Get("Content-Type"); !strings.HasPrefix(c, "application/json") {
		t.Errorf("%s: o Content-Type e %q; o certo e application/json", pedido, c)
	}
	var veio, certo any
	if err := json.Unmarshal(w.Body.Bytes(), &veio); err != nil {
		t.Errorf("%s: a resposta nao e JSON (%v):\n%s", pedido, err, w.Body.String())
		return
	}
	if esperado == "erro" {
		m, _ := veio.(map[string]any)
		if texto, _ := m["erro"].(string); texto == "" || len(m) != 1 {
			t.Errorf("%s: a resposta deve ser {\"erro\": \"...\"}; veio:\n%s", pedido, w.Body.String())
		}
		return
	}
	if err := json.Unmarshal([]byte(esperado), &certo); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(veio, certo) {
		t.Errorf("%s: a resposta foi:\n%s\no certo e:\n%s", pedido, w.Body.String(), esperado)
	}
}
